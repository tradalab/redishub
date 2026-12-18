package svc

import (
	"context"
	"errors"
	"strings"

	"github.com/tradalab/scorix/fault"
	"github.com/tradalab/scorix/kernel"
)

var staticDangerousCmds = nameSet(
	"bgrewriteaof", "bgsave", "config", "debug", "eval", "eval_ro", "evalsha", "evalsha_ro", "failover", "fcall", "fcall_ro", "flushall",
	"flushdb", "function", "info", "keys", "lastsave", "latency", "migrate", "module", "monitor", "pfdebug", "pfselftest", "psync",
	"replconf", "replicaof", "restore", "restore-asking", "role", "save", "shutdown", "slaveof",
	"slowlog", "sort", "swapdb", "sync",
)

var safeSubcommands = map[string]map[string]struct{}{
	"acl": nameSet("cat", "genpass", "help", "whoami"),
	"client": nameSet("caching", "getname", "getredir", "help", "id", "info", "no-touch", "reply", "setinfo",
		"setname", "tracking", "trackinginfo"),
	"cluster": nameSet("countkeysinslot", "getkeysinslot", "help", "info", "keyslot", "links", "myid", "myshardid",
		"nodes", "replicas", "shards", "slaves", "slots"),
}

func nameSet(names ...string) map[string]struct{} {
	out := make(map[string]struct{}, len(names))
	for _, n := range names {
		out[n] = struct{}{}
	}
	return out
}

func commandWords(args []string) (name, sub string) {
	if len(args) > 0 {
		name = strings.ToLower(args[0])
	}
	if len(args) > 1 {
		sub = strings.ToLower(args[1])
	}
	return name, sub
}

func (c *Client) Dangerous(args []string) bool {
	name, sub := commandWords(args)
	if name == "" {
		return false
	}
	if safe, container := safeSubcommands[name]; container {
		_, ok := safe[sub]
		return !ok
	}
	if _, ok := staticDangerousCmds[name]; ok {
		return true
	}
	_, ok := c.dangerousCmds[name]
	return ok
}

func NeedsStepUp(args []string) bool {
	name, sub := commandWords(args)
	switch name {
	case "flushdb", "flushall", "shutdown", "swapdb", "replicaof", "slaveof", "debug", "eval", "evalsha", "fcall":
		return true
	case "config":
		return sub == "set"
	case "script":
		return sub == "flush" || sub == "load"
	case "function":
		return sub == "flush" || sub == "delete" || sub == "load" || sub == "restore"
	case "acl":
		return sub == "setuser" || sub == "deluser"
	case "module":
		return sub == "load" || sub == "loadex"
	}
	return false
}

func RunsServerCode(args []string) bool {
	name, sub := commandWords(args)
	switch name {
	case "eval", "eval_ro", "evalsha", "evalsha_ro", "fcall", "fcall_ro":
		return true
	case "script", "function":
		return sub == "load"
	}
	return false
}

func (s *ServiceContext) Protected(ctx context.Context, connectionID string) (bool, error) {
	c, err := s.ConnectionModel.FindOne(ctx, connectionID)
	if err != nil {
		return true, err
	}
	return c.Protected > 0, nil
}

func (s *ServiceContext) RequireStepUpIfProtected(ctx context.Context, connectionID string) error {
	protected, err := s.Protected(ctx, connectionID)
	if err != nil {
		return err
	}
	if protected {
		return RequireProtectedStepUp(ctx)
	}
	return nil
}

func RequireProtectedStepUp(ctx context.Context) error {
	err := kernel.RequireRecentSignIn(ctx, StepUpWindow)
	if fe, ok := errors.AsType[*fault.Error](err); ok {
		return fe.With("protected", true)
	}
	return err
}
