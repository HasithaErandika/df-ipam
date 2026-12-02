package snmp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"dfipam/api/internal/modules/monitoring"
	"dfipam/api/internal/platform/db"
	"dfipam/api/internal/platform/secrets"
)

var (
	ErrBusy    = errors.New("a switch read is already running")
	ErrTooSoon = errors.New("the switches were read less than a minute ago")
)

// Config is what an Admin set in System > Switches.
type Config struct {
	Enabled         bool `json:"enabled"`
	IntervalMinutes int  `json:"intervalMinutes"`
}

// LoadConfig reads the settings, with defaults for those never saved.
func LoadConfig(ctx context.Context, conn db.Conn) (Config, error) {
	cfg := Config{IntervalMinutes: 15}
	rows, err := conn.Query(ctx, `SELECT key, value FROM settings WHERE key IN ('snmp.enabled', 'snmp.interval_minutes')`)
	if err != nil {
		return cfg, err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var v json.RawMessage
		if err := rows.Scan(&k, &v); err != nil {
			return cfg, err
		}
		if k == "snmp.enabled" {
			_ = json.Unmarshal(v, &cfg.Enabled)
		} else {
			_ = json.Unmarshal(v, &cfg.IntervalMinutes)
		}
	}
	return cfg, rows.Err()
}

// Status is how the last read went, kept in memory. Each switch's own result
// is in the switches table.
type Status struct {
	Running  bool       `json:"running"`
	LastRun  *time.Time `json:"lastRun"`
	LastOK   *time.Time `json:"lastOk"`
	Error    string     `json:"error"`
	Switches int        `json:"switches"`
	Failed   int        `json:"failed"`
}

// Syncer reads every enabled switch on a schedule when switched on, and on request.
type Syncer struct {
	conn       db.Conn
	keys       *secrets.Keyring
	trigger    chan struct{}
	mu         sync.Mutex
	status     Status
	lastManual time.Time
}

func NewSyncer(conn db.Conn, keys *secrets.Keyring) *Syncer {
	return &Syncer{conn: conn, keys: keys, trigger: make(chan struct{}, 1)}
}

func (s *Syncer) Keys() *secrets.Keyring { return s.keys }

func (s *Syncer) Snapshot() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// Trigger asks for a read now, a minute apart at most.
func (s *Syncer) Trigger() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status.Running {
		return ErrBusy
	}
	if time.Since(s.lastManual) < time.Minute {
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

// Run reads on the configured interval while switched on. "Read now" works
// while it is off. It returns when ctx ends.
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
		cfg, err := LoadConfig(ctx, s.conn)
		wait = time.Minute
		if err == nil && cfg.IntervalMinutes > 0 {
			wait = time.Duration(cfg.IntervalMinutes) * time.Minute
		}
		if err != nil || (!cfg.Enabled && !manual) {
			continue
		}
		if err := s.Sync(ctx); err != nil && ctx.Err() == nil {
			slog.WarnContext(ctx, "switch read failed", "error", err)
		}
	}
}

// Sync reads every enabled switch once, four at a time, and records what they
// say. One switch failing doesn't stop the others.
func (s *Syncer) Sync(ctx context.Context) error {
	now := time.Now()
	s.mu.Lock()
	s.status.Running, s.status.LastRun = true, &now
	s.mu.Unlock()
	results, err := s.readAll(ctx)
	if err == nil {
		err = save(ctx, s.conn, results)
	}
	if err == nil {
		err = monitoring.New(s.conn).Evaluate(ctx)
	}
	failed := 0
	for _, r := range results {
		if r.err != nil {
			failed++
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status.Running, s.status.Switches, s.status.Failed = false, len(results), failed
	switch {
	case err != nil:
		s.status.Error = err.Error()
	case failed > 0:
		s.status.Error = fmt.Sprintf("%d of %d switches didn't answer; see each switch", failed, len(results))
	default:
		done := time.Now()
		s.status.Error, s.status.LastOK = "", &done
	}
	return err
}

func (s *Syncer) readAll(ctx context.Context) ([]result, error) {
	rows, err := db.All[targetRow](ctx, s.conn, targetSelect+` WHERE enabled ORDER BY name`)
	if err != nil {
		return nil, err
	}
	results := make([]result, len(rows))
	slots := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, r := range rows {
		results[i].id = r.ID
		t, err := r.target(s.keys)
		if err != nil {
			results[i].err = err
			continue
		}
		wg.Add(1)
		slots <- struct{}{}
		go func() {
			defer func() { <-slots; wg.Done() }()
			results[i].table, results[i].err = t.Read(ctx)
		}()
	}
	wg.Wait()
	return results, nil
}
