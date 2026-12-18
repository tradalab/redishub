package svc

import (
	"strings"
	"testing"
)

func TestCommandsThatDestroyOrHandOverAServerAskForAStepUp(t *testing.T) {
	for _, cmd := range []string{
		"FLUSHDB", "flushall ASYNC", "CONFIG SET maxmemory 1mb", "SHUTDOWN NOSAVE", "SWAPDB 0 1", "SCRIPT FLUSH",
		"FUNCTION FLUSH", "FUNCTION DELETE lib", "REPLICAOF host 6379", "SLAVEOF NO ONE", "ACL SETUSER bob on",
		"ACL DELUSER bob", "DEBUG SLEEP 0", "MODULE LOAD /x.so", "MODULE LOADEX /x.so",
	} {
		if !NeedsStepUp(strings.Fields(cmd)) {
			t.Errorf("%s does not ask for a recent sign-in", cmd)
		}
	}
	for _, cmd := range []string{"CONFIG GET maxmemory", "SCRIPT EXISTS abc", "FUNCTION LIST", "ACL WHOAMI", "MODULE LIST", "GET k"} {
		if NeedsStepUp(strings.Fields(cmd)) {
			t.Errorf("%s asks for a recent sign-in", cmd)
		}
	}
}

func TestCommandsThatRunOrReplaceServerSideCodeNeedTheSameStepUpAsFlushall(t *testing.T) {
	for _, cmd := range []string{
		"EVAL x 0", "evalsha abc 0", "FCALL f 0", "SCRIPT LOAD x", "SCRIPT FLUSH", "FUNCTION LOAD x",
		"FUNCTION RESTORE x", "FUNCTION FLUSH", "FUNCTION DELETE lib",
	} {
		if !NeedsStepUp(strings.Fields(cmd)) {
			t.Errorf("%s runs or replaces server-side code without a recent sign-in", cmd)
		}
	}
	for _, cmd := range []string{"EVAL_RO x 0", "EVALSHA_RO abc 0", "FCALL_RO f 0", "SCRIPT EXISTS abc", "SCRIPT KILL", "FUNCTION LIST", "FUNCTION DUMP"} {
		if NeedsStepUp(strings.Fields(cmd)) {
			t.Errorf("%s asks for a recent sign-in though Redis keeps it from writing", cmd)
		}
	}
}

func TestOnlyReadOnlyCommandsCountAsReads(t *testing.T) {
	static := &Client{}
	served := &Client{readCmds: nameSet("get", "zrange")}
	for _, c := range []*Client{static, served} {
		for _, cmd := range []string{"GET k", "ZRANGE z 0 -1", "PING", "OBJECT ENCODING k", "CONFIG GET x", "XINFO STREAM s"} {
			if !c.ReadOnlyCommand(strings.Fields(cmd)) {
				t.Errorf("%s is not taken as a read", cmd)
			}
		}
		for _, cmd := range []string{"SET k v", "DEL k", "PUBLISH ch m", "OBJECT FREQ-SET k", "CONFIG SET x y", "SUBSCRIBE ch", ""} {
			if c.ReadOnlyCommand(strings.Fields(cmd)) {
				t.Errorf("%q is taken as a read", cmd)
			}
		}
	}
	if served.ReadOnlyCommand([]string{"STRLEN", "k"}) {
		t.Error("the static table overrode what the server says is not read-only")
	}
}

func TestReadOnlyScriptsStillRunServerCodeSoAReadGrantCannotStartThem(t *testing.T) {
	c := &Client{}
	for _, cmd := range []string{"EVAL_RO x 0", "evalsha_ro abc 0", "FCALL_RO f 0"} {
		args := strings.Fields(cmd)
		if !RunsServerCode(args) {
			t.Errorf("%s does not count as server code", cmd)
		}
		if !c.Dangerous(args) {
			t.Errorf("%s skips the dangerous gate and runs on a read grant", cmd)
		}
	}
}
