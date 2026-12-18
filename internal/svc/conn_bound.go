package svc

var connBoundCmds = nameSet(
	"multi", "exec", "discard", "watch", "unwatch",
	"subscribe", "psubscribe", "ssubscribe", "unsubscribe", "punsubscribe", "sunsubscribe",
	"monitor", "select", "auth", "hello", "reset", "quit", "readonly", "readwrite",
)

var connBoundClientSubcommands = nameSet("reply", "setname", "tracking", "caching", "no-evict", "no-touch", "setinfo")

func ChangesConnectionState(args []string) bool {
	name, sub := commandWords(args)
	if name == "client" {
		_, ok := connBoundClientSubcommands[sub]
		return ok
	}
	_, ok := connBoundCmds[name]
	return ok
}
