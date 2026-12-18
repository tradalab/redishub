package svc

import (
	"context"
	"time"
)

var MonitorRecheck = 30 * time.Second

type monitorSlot struct {
	cancel context.CancelFunc
}

func (c *Client) StartMonitor(owner string, cancel context.CancelFunc) (release func() bool) {
	slot := &monitorSlot{cancel: cancel}
	c.monitorMu.Lock()
	prev := c.monitors[owner]
	if c.monitors == nil {
		c.monitors = map[string]*monitorSlot{}
	}
	c.monitors[owner] = slot
	c.monitorMu.Unlock()
	if prev != nil {
		prev.cancel()
	}
	return func() bool {
		c.monitorMu.Lock()
		defer c.monitorMu.Unlock()
		if c.monitors[owner] != slot {
			return false
		}
		delete(c.monitors, owner)
		return true
	}
}

func (c *Client) StopMonitor(owner string) {
	c.monitorMu.Lock()
	slot := c.monitors[owner]
	c.monitorMu.Unlock()
	if slot != nil {
		slot.cancel()
	}
}

func (c *Client) Monitoring(owner string) bool {
	c.monitorMu.Lock()
	defer c.monitorMu.Unlock()
	return c.monitors[owner] != nil
}

func (c *Client) StopAllMonitors() {
	c.monitorMu.Lock()
	slots := c.monitors
	c.monitors = nil
	c.monitorMu.Unlock()
	for _, s := range slots {
		s.cancel()
	}
}
