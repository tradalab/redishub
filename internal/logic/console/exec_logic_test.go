package console

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/tradalab/scorix/app"
	"github.com/tradalab/scorix/fault"

	"github.com/tradalab/rdms/internal/svc"
	"github.com/tradalab/rdms/internal/types"
)

func TestTheConsoleRefusesCommandsThatChangeASharedConnectionBeforeAskingForPermission(t *testing.T) {
	for _, tc := range []struct{ input, command string }{
		{"MULTI", "MULTI"},
		{"subscribe news", "SUBSCRIBE"},
		{"SELECT 3", "SELECT"},
		{"client reply off", "CLIENT REPLY"},
	} {
		l := NewExecLogic(context.Background(), &svc.ServiceContext{})
		err := l.Exec(&types.ConsoleInputEvent{ConnectionId: "c1", Command: tc.input}, app.Sink[types.ConsoleOutputEvent]{})
		if fault.CodeOf(err) != fault.CodeInvalid {
			t.Fatalf("%s: err = %v, want code %s", tc.input, err, fault.CodeInvalid)
		}
		var f *fault.Error
		if !errors.As(err, &f) || f.Details["command"] != tc.command {
			t.Errorf("%s: details = %v, want command %s", tc.input, f, tc.command)
		}
	}
}

func TestMultiOrSelectWithoutAConsoleSessionSaysTheyNeedOne(t *testing.T) {
	for _, input := range []string{"MULTI", "SELECT 3", "watch k"} {
		l := NewExecLogic(context.Background(), &svc.ServiceContext{})
		err := l.Exec(&types.ConsoleInputEvent{ConnectionId: "c1", Command: input}, app.Sink[types.ConsoleOutputEvent]{})
		if fault.CodeOf(err) != fault.CodeInvalid || !strings.Contains(err.Error(), "console session") || strings.Contains(err.Error(), "cannot follow") {
			t.Errorf("%s without a session: %v", input, err)
		}
	}
	l := NewExecLogic(context.Background(), &svc.ServiceContext{})
	err := l.Exec(&types.ConsoleInputEvent{ConnectionId: "c1", Command: "subscribe news"}, app.Sink[types.ConsoleOutputEvent]{})
	if err == nil || strings.Contains(err.Error(), "console session") {
		t.Errorf("subscribe, which no session runs either: %v", err)
	}
}
