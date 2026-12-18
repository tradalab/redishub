package svc

import (
	"context"
	"testing"
	"time"

	"github.com/tradalab/scorix/fault"
)

func TestAConsoleSessionKeepsItsTransactionAndDatabaseOffTheSharedPool(t *testing.T) {
	srv, cfg := newMiniredis(t)
	m := NewManager()
	t.Cleanup(m.CloseAll)
	c, err := m.Add(cfg, nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	s, err := m.ConsoleSession("user:ana", c, "tab1", true)
	if err != nil || s == nil {
		t.Fatalf("open a session: %v", err)
	}
	for _, cmd := range [][]any{{"SELECT", "1"}, {"MULTI"}, {"SET", "k", "v"}, {"EXEC"}} {
		if _, err := s.Do(ctx, cmd...); err != nil {
			t.Fatalf("%v: %v", cmd, err)
		}
	}
	srv.Select(1)
	if !srv.Exists("k") {
		t.Fatal("the transaction did not write k into database 1")
	}
	srv.Select(0)
	if srv.Exists("k") {
		t.Fatal("the session's SELECT reached database 0")
	}
	if err := c.Rdb.Set(ctx, "shared", "v", 0).Err(); err != nil {
		t.Fatal(err)
	}
	if !srv.Exists("shared") {
		t.Fatal("the shared pool followed the session's SELECT")
	}
	again, _ := m.ConsoleSession("user:ana", c, "tab1", false)
	if again != s {
		t.Fatal("the next command of the same console tab did not find its session")
	}
	other, _ := m.ConsoleSession("user:bob", c, "tab1", false)
	if other != nil {
		t.Fatal("another user's command landed on ana's session")
	}
}

func TestConsoleSessionsAreCappedPerUser(t *testing.T) {
	_, cfg := newMiniredis(t)
	m := NewManager()
	m.consoleMax = 2
	t.Cleanup(m.CloseAll)
	c, err := m.Add(cfg, nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, tab := range []string{"a", "b"} {
		if _, err := m.ConsoleSession("user:ana", c, tab, true); err != nil {
			t.Fatalf("session %s: %v", tab, err)
		}
	}
	if _, err := m.ConsoleSession("user:ana", c, "c", true); fault.CodeOf(err) != fault.CodeOverloaded {
		t.Fatalf("a third session for ana gave %v, want overloaded", err)
	}
	if _, err := m.ConsoleSession("user:bob", c, "c", true); err != nil {
		t.Fatalf("ana's cap stopped bob: %v", err)
	}
}

func TestAnIdleConsoleSessionClosesAndFreesItsSlot(t *testing.T) {
	_, cfg := newMiniredis(t)
	m := NewManager()
	m.consoleIdle = 50 * time.Millisecond
	t.Cleanup(m.CloseAll)
	c, err := m.Add(cfg, nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	s, err := m.ConsoleSession("user:ana", c, "tab1", true)
	if err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for m.ConsoleSessionsHeld("user:ana") != 0 {
		if time.Now().After(deadline) {
			t.Fatal("an idle session never closed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := s.Do(context.Background(), "PING"); err == nil {
		t.Fatal("a closed session still ran a command")
	}
	if found, _ := m.ConsoleSession("user:ana", c, "tab1", false); found != nil {
		t.Fatal("the closed session is still found")
	}
}

func TestConsoleSessionsCloseOnDisconnectAndWhenTheUserGoes(t *testing.T) {
	_, cfg := newMiniredis(t)
	m := NewManager()
	t.Cleanup(m.CloseAll)
	c, err := m.Add(cfg, nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.ConsoleSession("user:ana", c, "tab1", true); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ConsoleSession("user:bob", c, "tab1", true); err != nil {
		t.Fatal(err)
	}
	m.RemoveOwner("user:ana")
	if m.ConsoleSessionsHeld("user:ana") != 0 || m.ConsoleSessionsHeld("user:bob") != 1 {
		t.Fatalf("after ana went: ana holds %d, bob %d; want 0 and 1", m.ConsoleSessionsHeld("user:ana"), m.ConsoleSessionsHeld("user:bob"))
	}
	m.RemoveConnection(cfg.ID)
	if m.ConsoleSessionsHeld("user:bob") != 0 {
		t.Fatal("closing the connection left bob's session open")
	}
}

func TestAnEndedConsoleSessionIsReportedOnceToItsOwnTab(t *testing.T) {
	_, cfg := newMiniredis(t)
	m := NewManager()
	m.consoleIdle = 50 * time.Millisecond
	t.Cleanup(m.CloseAll)
	c, err := m.Add(cfg, nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.ConsoleSession("user:ana", c, "tab1", true); err != nil {
		t.Fatal(err)
	}
	if m.TakeEndedConsole("user:ana", c, "tab1") {
		t.Fatal("a live session was reported ended")
	}
	deadline := time.Now().Add(5 * time.Second)
	for m.ConsoleSessionsHeld("user:ana") != 0 {
		if time.Now().After(deadline) {
			t.Fatal("an idle session never closed")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if m.TakeEndedConsole("user:bob", c, "tab1") || m.TakeEndedConsole("user:ana", c, "tab2") {
		t.Fatal("another user's or tab's console heard of ana's ended session")
	}
	if !m.TakeEndedConsole("user:ana", c, "tab1") {
		t.Fatal("the tab whose session went idle was not told")
	}
	if m.TakeEndedConsole("user:ana", c, "tab1") {
		t.Fatal("the end of one session was reported twice")
	}
}
