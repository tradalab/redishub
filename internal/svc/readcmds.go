package svc

var staticReadCmds = nameSet(
	"get", "mget", "strlen", "getrange", "substr", "exists", "type", "ttl", "pttl", "expiretime", "pexpiretime",
	"scan", "dbsize", "randomkey", "dump", "touch", "lcs", "getbit", "bitcount", "bitpos", "bitfield_ro",
	"hget", "hmget", "hgetall", "hkeys", "hvals", "hlen", "hexists", "hstrlen", "hscan", "hrandfield",
	"lrange", "lindex", "llen", "lpos",
	"smembers", "sismember", "smismember", "scard", "srandmember", "sscan", "sinter", "sintercard", "sunion", "sdiff",
	"zrange", "zrangebyscore", "zrangebylex", "zrevrange", "zrevrangebyscore", "zrevrangebylex", "zrank", "zrevrank",
	"zscore", "zmscore", "zcard", "zcount", "zlexcount", "zscan", "zrandmember", "zinter", "zintercard", "zunion", "zdiff",
	"xrange", "xrevrange", "xlen", "xread", "xpending",
	"pfcount", "geopos", "geodist", "geohash", "geosearch", "georadius_ro", "georadiusbymember_ro",
	"json.get", "json.mget", "json.type", "json.strlen", "json.arrlen", "json.arrindex", "json.objkeys", "json.objlen", "json.resp",
	"graph.ro_query", "graph.explain", "graph.list", "graph.slowlog",
)

var harmlessCmds = nameSet("ping", "echo", "time")

var readOnlySubcommands = map[string]map[string]struct{}{
	"object":  nameSet("encoding", "freq", "idletime", "refcount", "help"),
	"memory":  nameSet("usage", "stats", "doctor", "malloc-stats", "help"),
	"xinfo":   nameSet("stream", "groups", "consumers", "help"),
	"pubsub":  nameSet("channels", "numpat", "numsub", "shardchannels", "shardnumsub", "help"),
	"command": nameSet("count", "docs", "getkeys", "getkeysandflags", "info", "list", "help"),
	"client":  nameSet("getname", "id", "info", "help", "trackinginfo", "getredir"),
	"cluster": nameSet("countkeysinslot", "getkeysinslot", "help", "info", "keyslot", "links", "myid", "myshardid",
		"nodes", "replicas", "shards", "slaves", "slots"),
	"acl":      nameSet("cat", "whoami", "help"),
	"config":   nameSet("get", "help"),
	"function": nameSet("list", "dump", "stats", "help"),
	"script":   nameSet("exists", "help"),
}

func (c *Client) ReadOnlyCommand(args []string) bool {
	name, sub := commandWords(args)
	if name == "" {
		return false
	}
	if subs, container := readOnlySubcommands[name]; container {
		_, ok := subs[sub]
		return ok
	}
	if _, ok := harmlessCmds[name]; ok {
		return true
	}
	if c.readCmds != nil {
		_, ok := c.readCmds[name]
		return ok
	}
	_, ok := staticReadCmds[name]
	return ok
}
