package svc

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/tradalab/scorix/fault"
)

const (
	ConsoleSessionIdle     = 5 * time.Minute
	ConsoleSessionsPerUser = 4
	endedConsolesKept      = 256
)

var errConsoleSessionEnded = errors.New("the console session ended (idle, disconnected or changed); run the command again to start a new one")

var pinnableCmds = nameSet("multi", "exec", "discard", "watch", "unwatch", "select")

func PinnableCommand(args []string) bool {
	name, _ := commandWords(args)
	_, ok := pinnableCmds[name]
	return ok
}

type ConsoleSession struct {
	mu      sync.Mutex
	key     string
	caller  string
	parent  *Client
	rdb     *redis.Client
	conn    *redis.Conn
	timerMu sync.Mutex
	timer   *time.Timer
	idle    time.Duration
	busy    atomic.Bool
	closed  atomic.Bool
	onEnd   func(caller string)
}

type consoleCounter struct {
	mu sync.Mutex
	n  map[string]int
}

func (c *consoleCounter) take(caller string, max int) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n == nil {
		c.n = map[string]int{}
	}
	if c.n[caller] >= max {
		return false
	}
	c.n[caller]++
	return true
}

func (c *consoleCounter) give(caller string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.n[caller] <= 1 {
		delete(c.n, caller)
		return
	}
	c.n[caller]--
}

func (c *consoleCounter) held(caller string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n[caller]
}

func consoleKey(caller, session string) string {
	return caller + "\x00" + session
}

func (m *ClientManager) ConsoleSession(caller string, c *Client, session string, open bool) (*ConsoleSession, error) {
	if session == "" {
		return nil, nil
	}
	key := consoleKey(caller, session)
	c.consolesMu.Lock()
	defer c.consolesMu.Unlock()
	if s, ok := c.consoles[key]; ok && !s.closed.Load() {
		return s, nil
	}
	if !open {
		return nil, nil
	}
	single, ok := c.Rdb.(*redis.Client)
	if !ok {
		return nil, fault.New(fault.CodeInvalid, "the console runs MULTI, EXEC, WATCH and SELECT only on a standalone or sentinel connection, not on a cluster").
			With("command", "MULTI")
	}
	limit := m.consoleMax
	if limit <= 0 {
		limit = ConsoleSessionsPerUser
	}
	if !m.consoleCount.take(caller, limit) {
		return nil, fault.Errorf(fault.CodeOverloaded, "you already hold %d console sessions with their own Redis connection; close a console tab or wait for one to go idle", limit)
	}
	opt := *single.Options()
	opt.PoolSize = 1
	opt.MinIdleConns = 0
	opt.MaxIdleConns = 1
	opt.MaxActiveConns = 1
	opt.ConnMaxIdleTime = -1
	opt.ConnMaxLifetime = 0
	rdb := redis.NewClient(&opt)
	rdb.AddHook(&readOnlyHook{cli: c})
	idle := m.consoleIdle
	if idle <= 0 {
		idle = ConsoleSessionIdle
	}
	s := &ConsoleSession{key: key, caller: caller, parent: c, rdb: rdb, conn: rdb.Conn(), idle: idle, onEnd: m.consoleCount.give}
	s.timerMu.Lock()
	s.timer = time.AfterFunc(idle, s.expire)
	s.timerMu.Unlock()
	if c.consoles == nil {
		c.consoles = map[string]*ConsoleSession{}
	}
	c.consoles[key] = s
	return s, nil
}

func (m *ClientManager) TakeEndedConsole(caller string, c *Client, session string) bool {
	if session == "" {
		return false
	}
	key := consoleKey(caller, session)
	c.consolesMu.Lock()
	defer c.consolesMu.Unlock()
	if _, ended := c.endedConsoles[key]; !ended {
		return false
	}
	delete(c.endedConsoles, key)
	return true
}

func (s *ConsoleSession) Do(ctx context.Context, args ...any) (any, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed.Load() {
		return nil, errConsoleSessionEnded
	}
	s.busy.Store(true)
	s.rearm()
	res, err := s.conn.Do(ctx, args...).Result()
	s.busy.Store(false)
	s.rearm()
	var reply redis.Error
	if err != nil && !errors.As(err, &reply) {
		s.Close()
	}
	return res, err
}

func (s *ConsoleSession) rearm() {
	s.timerMu.Lock()
	defer s.timerMu.Unlock()
	s.timer.Reset(s.idle)
}

func (s *ConsoleSession) expire() {
	if s.busy.Load() {
		s.rearm()
		return
	}
	s.Close()
}

func (s *ConsoleSession) Close() {
	if !s.closed.CompareAndSwap(false, true) {
		return
	}
	s.timerMu.Lock()
	s.timer.Stop()
	s.timerMu.Unlock()
	s.parent.consolesMu.Lock()
	if s.parent.consoles[s.key] == s {
		delete(s.parent.consoles, s.key)
		if s.parent.endedConsoles == nil || len(s.parent.endedConsoles) >= endedConsolesKept {
			s.parent.endedConsoles = map[string]struct{}{}
		}
		s.parent.endedConsoles[s.key] = struct{}{}
	}
	s.parent.consolesMu.Unlock()
	_ = s.conn.Close()
	_ = s.rdb.Close()
	s.onEnd(s.caller)
}

func (c *Client) closeConsoles(caller string) {
	c.consolesMu.Lock()
	var ending []*ConsoleSession
	for _, s := range c.consoles {
		if caller == "" || s.caller == caller {
			ending = append(ending, s)
		}
	}
	c.consolesMu.Unlock()
	for _, s := range ending {
		s.Close()
	}
}

func (m *ClientManager) CloseConsoles(id, caller string) {
	m.mu.RLock()
	var on []*Client
	for _, c := range m.clients {
		if id == "" || c.Cfg.ID == id {
			on = append(on, c)
		}
	}
	m.mu.RUnlock()
	for _, c := range on {
		c.closeConsoles(caller)
	}
}

func (m *ClientManager) ConsoleSessionsHeld(caller string) int {
	return m.consoleCount.held(caller)
}
