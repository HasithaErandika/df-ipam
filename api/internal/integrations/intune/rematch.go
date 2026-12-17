package intune

import (
	"context"
	"time"
)

// staleAfter is how long a read may be applied again to new sightings. Past
// it, a failing Intune connection stops vouching for devices.
const staleAfter = 24 * time.Hour

// cache is the last good read of each list, kept in memory so it can be
// applied to sightings that appear between reads.
type cache struct {
	devs        []Device
	departments map[string]string
	devsAt      time.Time
	ents        []EntraDevice
	entsAt      time.Time
}

// Rematch applies the last good read again, without calling Graph, so devices
// a scan or the FortiGate found since then carry their Intune and Entra ID
// details before the alert rules run (and, when switched on, approve them).
// It does nothing while Intune is switched off or its last read is stale.
func (s *Syncer) Rematch(ctx context.Context) error {
	if s == nil {
		return nil
	}
	s.apply.Lock()
	defer s.apply.Unlock()
	c := s.last
	if c.devsAt.IsZero() && c.entsAt.IsZero() {
		return nil
	}
	if cfg, err := Load(ctx, s.conn); err != nil || !cfg.Enabled {
		return err
	}
	if !c.devsAt.IsZero() && time.Since(c.devsAt) < staleAfter {
		if _, err := save(ctx, s.conn, c.devs, c.departments, c.devsAt); err != nil {
			return err
		}
	}
	if !c.entsAt.IsZero() && time.Since(c.entsAt) < staleAfter {
		if _, err := saveEntra(ctx, s.conn, c.ents, c.entsAt); err != nil {
			return err
		}
	}
	return nil
}

// applyRead records a fresh read on the sightings and keeps each list that
// was read for Rematch. Departments stay as before when people weren't read.
func (s *Syncer) applyRead(ctx context.Context, r reading, dir *Directory, at time.Time) (matched, entraMatched int64, err, entraErr error) {
	s.apply.Lock()
	defer s.apply.Unlock()
	err, entraErr = r.err, r.entraErr
	if err == nil {
		deps := dir.departments()
		if matched, err = save(ctx, s.conn, r.devs, deps, at); err == nil {
			if deps == nil {
				deps = s.last.departments
			}
			s.last.devs, s.last.departments, s.last.devsAt = r.devs, deps, at
		}
	}
	if entraErr == nil {
		if entraMatched, entraErr = saveEntra(ctx, s.conn, r.ents, at); entraErr == nil {
			s.last.ents, s.last.entsAt = r.ents, at
		}
	}
	return matched, entraMatched, err, entraErr
}
