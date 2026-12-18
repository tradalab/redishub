package svc

import (
	"context"
	"sync"

	"github.com/tradalab/scorix/app"

	"github.com/tradalab/rdms/internal/events"
	"github.com/tradalab/rdms/internal/types"
)

type watchers struct {
	mu sync.Mutex
	by map[string]map[app.ClientID]bool
}

func (w *watchers) add(owner string, client app.ClientID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.by == nil {
		w.by = map[string]map[app.ClientID]bool{}
	}
	if w.by[owner] == nil {
		w.by[owner] = map[app.ClientID]bool{}
	}
	w.by[owner][client] = true
}

func (w *watchers) of(owner string) []app.ClientID {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := make([]app.ClientID, 0, len(w.by[owner]))
	for c := range w.by[owner] {
		out = append(out, c)
	}
	return out
}

func (w *watchers) drop(owner string, client app.ClientID) {
	w.mu.Lock()
	defer w.mu.Unlock()
	delete(w.by[owner], client)
	if len(w.by[owner]) == 0 {
		delete(w.by, owner)
	}
}

func (s *ServiceContext) Watch(ctx context.Context) {
	if client, ok := app.ClientFrom(ctx); ok {
		s.watching.add(CallerKey(ctx), client)
	}
}

func (s *ServiceContext) RouteStates(e events.Emitter) {
	s.RedisManager.OnState(func(owner string, ev *types.ClientStateEvent) {
		if owner == "" || !s.Web {
			events.EmitClientState(e, ev)
			return
		}
		for _, client := range s.watching.of(owner) {
			if !events.EmitClientStateTo(e, client, ev) {
				s.watching.drop(owner, client)
			}
		}
	})
}
