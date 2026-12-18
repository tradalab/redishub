package svc

import (
	"strings"
	"testing"
)

func TestCommandsThatLeaveAPooledConnectionChangedAreRefused(t *testing.T) {
	for _, tc := range []struct {
		cmd     string
		changes bool
	}{
		{"MULTI", true},
		{"exec", true},
		{"DISCARD", true},
		{"WATCH k", true},
		{"UNWATCH", true},
		{"SUBSCRIBE ch", true},
		{"PSUBSCRIBE ch*", true},
		{"SSUBSCRIBE ch", true},
		{"UNSUBSCRIBE", true},
		{"PUNSUBSCRIBE", true},
		{"SUNSUBSCRIBE", true},
		{"MONITOR", true},
		{"SELECT 2", true},
		{"AUTH user pass", true},
		{"HELLO 3", true},
		{"RESET", true},
		{"QUIT", true},
		{"READONLY", true},
		{"READWRITE", true},
		{"CLIENT REPLY OFF", true},
		{"client setname x", true},
		{"CLIENT TRACKING ON", true},
		{"CLIENT CACHING yes", true},
		{"CLIENT NO-EVICT on", true},
		{"CLIENT NO-TOUCH on", true},
		{"CLIENT SETINFO LIB-NAME x", true},
		{"CLIENT GETNAME", false},
		{"CLIENT LIST", false},
		{"GET k", false},
		{"PUBLISH ch m", false},
		{"PING", false},
		{"", false},
	} {
		if got := ChangesConnectionState(strings.Fields(tc.cmd)); got != tc.changes {
			t.Errorf("%q: ChangesConnectionState = %v, want %v", tc.cmd, got, tc.changes)
		}
	}
}
