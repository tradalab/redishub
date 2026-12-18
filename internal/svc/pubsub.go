package svc

import (
	"context"
	"errors"

	"github.com/redis/go-redis/v9"
)

var ErrPubSubStreamOpen = errors.New("pubsub stream already open for this connection")

type pubSubSlot struct {
	ps     *redis.PubSub
	active bool
}

func (c *Client) pubSubOf(owner string, create bool) *pubSubSlot {
	s := c.pubSubs[owner]
	if s == nil && create {
		if c.pubSubs == nil {
			c.pubSubs = map[string]*pubSubSlot{}
		}
		s = &pubSubSlot{ps: c.Rdb.Subscribe(context.Background())}
		c.pubSubs[owner] = s
	}
	return s
}

func (c *Client) WithPubSub(owner string, create bool, fn func(*redis.PubSub) error) error {
	c.pubSubMu.Lock()
	defer c.pubSubMu.Unlock()
	s := c.pubSubOf(owner, create)
	if s == nil {
		return nil
	}
	return fn(s.ps)
}

func (c *Client) OpenPubSubStream(owner string) (<-chan *redis.Message, func(), error) {
	c.pubSubMu.Lock()
	defer c.pubSubMu.Unlock()
	s := c.pubSubOf(owner, true)
	if s.active {
		return nil, nil, ErrPubSubStreamOpen
	}
	s.active = true
	release := func() {
		c.pubSubMu.Lock()
		if c.pubSubs[owner] == s {
			delete(c.pubSubs, owner)
		}
		c.pubSubMu.Unlock()
		_ = s.ps.Close()
	}
	return s.ps.Channel(), release, nil
}

func (c *Client) closePubSubs() {
	c.pubSubMu.Lock()
	slots := c.pubSubs
	c.pubSubs = nil
	c.pubSubMu.Unlock()
	for _, s := range slots {
		_ = s.ps.Close()
	}
}
