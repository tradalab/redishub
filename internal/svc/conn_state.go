package svc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/tradalab/rdms/internal/types"
)

const (
	StateIdle        = "idle"
	StateConnecting  = "connecting"
	StateConnected   = "connected"
	StateUnreachable = "unreachable"
)

type stateKey struct {
	id    string
	owner string
}

func (m *ClientManager) OnState(fn func(owner string, ev *types.ClientStateEvent)) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.onState = fn
}

func (m *ClientManager) States() []types.ClientStateEvent {
	return m.StatesFor("")
}

func (m *ClientManager) StatesFor(owner string) []types.ClientStateEvent {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	out := make([]types.ClientStateEvent, 0, len(m.states))
	for k, s := range m.states {
		if k.owner == "" || k.owner == owner {
			out = append(out, s)
		}
	}
	return out
}

func (m *ClientManager) publish(owner string, cur, next types.ClientStateEvent) {
	if next.State != cur.State {
		next.Since = time.Now().UnixMilli()
	}
	m.states[stateKey{next.ConnectionId, owner}] = next
	if next != cur && m.onState != nil {
		m.onState(owner, &next)
	}
}

func (m *ClientManager) connecting(id, owner string) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if _, ok := m.states[stateKey{id, owner}]; ok {
		return
	}
	m.publish(owner, types.ClientStateEvent{ConnectionId: id}, types.ClientStateEvent{ConnectionId: id, State: StateConnecting})
}

func (m *ClientManager) report(id, owner string, err error, latency time.Duration) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	cur, ok := m.states[stateKey{id, owner}]
	if !ok {
		// Removed meanwhile: a late heartbeat must not bring it back.
		return
	}
	next := cur
	if err == nil {
		next.State, next.Error, next.RetryAt = StateConnected, "", 0
		if latency >= 0 {
			next.LatencyMs = latency.Milliseconds()
		}
	} else {
		next.State, next.Error = StateUnreachable, err.Error()
	}
	m.publish(owner, cur, next)
}

func (m *ClientManager) retrying(cli *Client, at time.Time) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	if at.IsZero() {
		delete(m.retries, cli)
	} else {
		m.retries[cli] = at
	}
	key := stateKey{cli.Cfg.ID, cli.owner}
	cur, ok := m.states[key]
	if !ok || cur.State != StateUnreachable {
		return
	}
	now := time.Now()
	var soonest time.Time
	for c, t := range m.retries {
		if c.Cfg.ID == key.id && c.owner == key.owner && t.After(now) && (soonest.IsZero() || t.Before(soonest)) {
			soonest = t
		}
	}
	next := cur
	next.RetryAt = 0
	if !soonest.IsZero() {
		next.RetryAt = soonest.UnixMilli()
	}
	m.publish(key.owner, cur, next)
}

func (m *ClientManager) forget(id, owner string) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	m.forgetLocked(stateKey{id, owner})
}

func (m *ClientManager) forgetAll(id string) {
	m.stateMu.Lock()
	defer m.stateMu.Unlock()
	for k := range m.states {
		if k.id == id {
			m.forgetLocked(k)
		}
	}
}

func (m *ClientManager) forgetLocked(k stateKey) {
	if _, ok := m.states[k]; !ok {
		return
	}
	delete(m.states, k)
	if m.onState != nil {
		m.onState(k.owner, &types.ClientStateEvent{ConnectionId: k.id, State: StateIdle, Since: time.Now().UnixMilli()})
	}
}

func (m *ClientManager) openLocked(id, owner string) bool {
	for _, c := range m.clients {
		if c.Cfg.ID == id && c.owner == owner {
			return true
		}
	}
	return false
}

func (m *ClientManager) forgetUnused(id, owner string) {
	m.mu.RLock()
	open := m.openLocked(id, owner)
	m.mu.RUnlock()
	if !open {
		m.forget(id, owner)
	}
}

func (m *ClientManager) Probe(ctx context.Context, id string) error {
	var clients []*Client
	m.mu.RLock()
	owner := ""
	if m.perUser[id] {
		owner = CallerKey(ctx)
	}
	for _, c := range m.clients {
		if c.Cfg.ID == id && c.owner == owner {
			clients = append(clients, c)
		}
	}
	m.mu.RUnlock()
	if len(clients) == 0 {
		return fmt.Errorf("connection %s has no open client", id)
	}
	for _, c := range clients {
		_ = m.probe(ctx, c)
	}
	return nil
}

func (m *ClientManager) heartbeat(ctx context.Context, cli *Client) {
	defer m.retrying(cli, time.Time{})
	wait := m.beat
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if err := m.probe(ctx, cli); err != nil {
			if ctx.Err() != nil {
				return
			}
			wait = min(wait*2, 4*m.beat)
			m.retrying(cli, time.Now().Add(wait))
		} else {
			wait = m.beat
			m.retrying(cli, time.Time{})
		}
	}
}

const HeartbeatToken = "redishub:heartbeat"

func (m *ClientManager) probe(ctx context.Context, cli *Client) error {
	budget := time.Duration(cli.Cfg.DialTimeout+cli.Cfg.ExecTimeout) * time.Second
	if budget <= 0 || budget > m.probeBudget {
		budget = m.probeBudget
	}
	start := time.Now()
	done := make(chan error, 1)
	go func() { done <- cli.Rdb.Do(ctx, "PING", HeartbeatToken).Err() }()

	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(budget):
		m.report(cli.Cfg.ID, cli.owner, fmt.Errorf("no reply within %s", budget), -1)
		select {
		case err = <-done:
		case <-ctx.Done():
			return ctx.Err()
		}
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	m.report(cli.Cfg.ID, cli.owner, err, time.Since(start))
	return err
}

type stateHook struct {
	m     *ClientManager
	id    string
	owner string
}

func (h stateHook) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		conn, err := next(ctx, network, addr)
		if err != nil && ctx.Err() == nil && !errors.Is(err, net.ErrClosed) {
			h.m.report(h.id, h.owner, err, -1)
		}
		return conn, err
	}
}

func (h stateHook) ProcessHook(next redis.ProcessHook) redis.ProcessHook {
	return func(ctx context.Context, cmd redis.Cmder) error {
		err := next(ctx, cmd)
		h.observe(err)
		return err
	}
}

func (h stateHook) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return func(ctx context.Context, cmds []redis.Cmder) error {
		err := next(ctx, cmds)
		h.observe(err)
		return err
	}
}

// A timeout (a slow KEYS looks the same) or a client this app closed proves nothing either way.
func (h stateHook) observe(err error) {
	var reply redis.Error
	var nerr net.Error
	switch {
	case err == nil, errors.As(err, &reply):
		h.m.report(h.id, h.owner, nil, -1)
	case errors.Is(err, net.ErrClosed), errors.As(err, &nerr) && nerr.Timeout():
	case errors.As(err, &nerr), errors.Is(err, io.EOF), errors.Is(err, io.ErrUnexpectedEOF):
		h.m.report(h.id, h.owner, err, -1)
	}
}
