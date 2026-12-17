package intune

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"dfipam/api/internal/modules/monitoring"
	"dfipam/api/internal/platform/db"
)

const manualGap = time.Minute

var (
	ErrBusy    = errors.New("an Intune read is already running")
	ErrTooSoon = errors.New("intune was read less than a minute ago")
)

// Status is how the last read went, kept in memory.
type Status struct {
	Running bool       `json:"running"`
	LastRun *time.Time `json:"lastRun"`
	LastOK  *time.Time `json:"lastOk"`
	Error   string     `json:"error"`
	Devices int        `json:"devices"`
	Matched int64      `json:"matched"`
	// Entra ID is read after Intune, and fails on its own: a missing
	// permission for one doesn't stop the other.
	EntraError   string `json:"entraError"`
	EntraDevices int    `json:"entraDevices"`
	EntraMatched int64  `json:"entraMatched"`
	// People are read from Entra ID for departments and disabled accounts.
	UsersError  string `json:"usersError"`
	Users       int    `json:"users"`
	Deactivated int64  `json:"deactivated"`
}

// Syncer reads Intune on a schedule when it is enabled, and on request.
type Syncer struct {
	conn       db.Conn
	client     *Client
	trigger    chan struct{}
	mu         sync.Mutex
	status     Status
	lastManual time.Time
	// apply serialises writing a read to the sightings; last is guarded by it.
	apply sync.Mutex
	last  cache
}

// NewSyncer takes a nil client when the Entra app isn't configured.
func NewSyncer(conn db.Conn, client *Client) *Syncer {
	return &Syncer{conn: conn, client: client, trigger: make(chan struct{}, 1)}
}

// Configured says whether api/.env has the Entra app Graph is called with.
func (s *Syncer) Configured() bool { return s.client != nil }

func (s *Syncer) Snapshot() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// Trigger asks for a read now, a minute apart at most.
func (s *Syncer) Trigger() error {
	if s.client == nil {
		return ErrNotConfigured
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status.Running {
		return ErrBusy
	}
	if time.Since(s.lastManual) < manualGap {
		return ErrTooSoon
	}
	select {
	case s.trigger <- struct{}{}:
		s.lastManual = time.Now()
		return nil
	default:
		return ErrBusy
	}
}

// Run reads on the configured interval while enabled. It returns when ctx ends.
func (s *Syncer) Run(ctx context.Context) {
	wait := time.Minute
	for {
		manual := false
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		case <-s.trigger:
			manual = true
		}
		cfg, err := Load(ctx, s.conn)
		wait = time.Minute
		if err == nil && cfg.IntervalMinutes > 0 {
			wait = time.Duration(cfg.IntervalMinutes) * time.Minute
		}
		if err != nil || s.client == nil || (!cfg.Enabled && !manual) {
			continue
		}
		if err := s.Sync(ctx); err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "intune or entra read failed", "error", err)
		}
	}
}

// Sync reads Entra ID's people, Intune's devices and Entra ID's devices once,
// records each device's user on its sightings and, when switched on,
// deactivates people Entra ID disabled. Each source keeps its last good result
// when another fails. The alert rules then run at once, so devices Intune
// vouches for are approved now rather than after the next scan.
func (s *Syncer) Sync(ctx context.Context) error {
	now := time.Now()
	s.mu.Lock()
	s.status.Running, s.status.LastRun = true, &now
	s.mu.Unlock()
	r := s.client.readAll(ctx)
	var dir *Directory
	if r.usersErr == nil {
		d := directory(r.people)
		dir = &d
	}
	matched, entraMatched, err, entraErr := s.applyRead(ctx, r, dir, now)
	left, leaveErr := s.leavers(ctx, dir)
	if err == nil || entraErr == nil {
		err = errors.Join(err, s.evaluate(ctx))
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status.Running = false
	s.status.Error, s.status.Devices, s.status.Matched = errText(err), pick(err, len(r.devs), s.status.Devices), pick(err, matched, s.status.Matched)
	s.status.EntraError, s.status.EntraDevices, s.status.EntraMatched = errText(entraErr), pick(entraErr, len(r.ents), s.status.EntraDevices), pick(entraErr, entraMatched, s.status.EntraMatched)
	usersErr := errors.Join(r.usersErr, leaveErr)
	s.status.UsersError, s.status.Users, s.status.Deactivated = errText(usersErr), pick(usersErr, len(r.people), s.status.Users), pick(usersErr, left, s.status.Deactivated)
	if err == nil && entraErr == nil && usersErr == nil {
		done := time.Now()
		s.status.LastOK = &done
	}
	return errors.Join(err, entraErr, usersErr)
}

// evaluate runs the alert rules, which approve and keep owners in step.
func (s *Syncer) evaluate(ctx context.Context) error {
	if err := monitoring.New(s.conn).Evaluate(ctx); err != nil {
		return fmt.Errorf("devices were matched, but approving them failed: %w", err)
	}
	return nil
}

// Kick asks for a read soon, after an Admin saved the settings. Unlike
// Trigger it doesn't count against "Read now", and it never waits.
func (s *Syncer) Kick() {
	if s == nil || s.client == nil {
		return
	}
	select {
	case s.trigger <- struct{}{}:
	default:
	}
}

// leavers deactivates people disabled in Entra ID, when an Admin switched it on.
func (s *Syncer) leavers(ctx context.Context, dir *Directory) (int64, error) {
	if dir == nil {
		return 0, nil
	}
	cfg, err := Load(ctx, s.conn)
	if err != nil || !cfg.DisableLeavers {
		return 0, err
	}
	return Deactivate(ctx, s.conn, dir.Disabled)
}

// errText is the error's text, or "" when there is none.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// pick is the new value after a good read, and the old one after a failure.
func pick[T any](err error, fresh, old T) T {
	if err == nil {
		return fresh
	}
	return old
}
