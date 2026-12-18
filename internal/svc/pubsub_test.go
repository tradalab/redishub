package svc

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestEachCallerKeepsTheirOwnPubSubOnASharedConnection(t *testing.T) {
	_, cfg := newMiniredis(t)
	m := NewManager()
	t.Cleanup(m.CloseAll)
	c, err := m.Add(cfg, nil, nil, nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	anaCh, anaDone, err := c.OpenPubSubStream("user:ana")
	if err != nil {
		t.Fatal(err)
	}
	defer anaDone()
	if _, _, err := c.OpenPubSubStream("user:ana"); !errors.Is(err, ErrPubSubStreamOpen) {
		t.Fatalf("a second stream for the same caller opened: %v", err)
	}
	bobCh, bobDone, err := c.OpenPubSubStream("user:bob")
	if err != nil {
		t.Fatalf("bob cannot stream while ana does: %v", err)
	}

	subscribe := func(owner string, ch string) {
		if err := c.WithPubSub(owner, true, func(ps *redis.PubSub) error { return ps.Subscribe(ctx, ch) }); err != nil {
			t.Fatal(err)
		}
	}
	subscribe("user:ana", "news")
	subscribe("user:bob", "news")
	if err := c.WithPubSub("user:bob", false, func(ps *redis.PubSub) error { return ps.Unsubscribe(ctx) }); err != nil {
		t.Fatal(err)
	}
	bobDone()

	deadline := time.After(5 * time.Second)
	for {
		if err := c.Rdb.Publish(ctx, "news", "hi").Err(); err != nil {
			t.Fatal(err)
		}
		select {
		case msg := <-anaCh:
			if msg.Payload != "hi" {
				t.Fatalf("ana got %q", msg.Payload)
			}
			select {
			case msg, ok := <-bobCh:
				if ok {
					t.Fatalf("bob still receives after leaving: %v", msg)
				}
			default:
			}
			return
		case <-time.After(100 * time.Millisecond):
		case <-deadline:
			t.Fatal("bob unsubscribing and closing their stream cut ana's subscription")
		}
	}
}
