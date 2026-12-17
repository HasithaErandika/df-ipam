package intune

import (
	"context"
	"sync"
)

// reading is one read of Entra ID's people, Intune's devices and Entra ID's
// devices. Each part fails on its own: a missing permission for one doesn't
// stop the others.
type reading struct {
	people   []User
	usersErr error
	devs     []Device
	err      error
	ents     []EntraDevice
	entraErr error
}

// readAll gets one token and reads the three lists at the same time.
func (c *Client) readAll(ctx context.Context) reading {
	tok, err := c.token(ctx)
	if err != nil {
		return reading{usersErr: err, err: err, entraErr: err}
	}
	var r reading
	var wg sync.WaitGroup
	wg.Add(3)
	go func() {
		defer wg.Done()
		r.people, r.usersErr = pages[User](ctx, c, tok, users, "User.Read.All")
	}()
	go func() {
		defer wg.Done()
		r.devs, r.err = pages[Device](ctx, c, tok, devices, "DeviceManagementManagedDevices.Read.All")
	}()
	go func() {
		defer wg.Done()
		r.ents, r.entraErr = pages[EntraDevice](ctx, c, tok, entraDevices, "Device.Read.All (and User.Read.All)")
	}()
	wg.Wait()
	return r
}
