package engine

import (
	"context"
	"sync"

	"github.com/zeithrold/block/internal/authlib"
)

// A profile prompt owns its cache and in-flight requests. Its server is fixed,
// so UUIDs are sufficient to identify avatars within it.
type authlibAvatars struct {
	ctx    context.Context
	server authlib.Client
	slots  chan struct{}
	mu     sync.Mutex
	loads  map[string]*avatarLoad
}

type avatarLoad struct {
	done  chan struct{}
	value string
}

func (t AuthlibSignInTask) ProfileAvatar(ctx context.Context, id InputRequestID, index int) string {
	request, ok := t.inputPayload(id).(AuthlibProfileRequest)
	if !ok || request.avatars == nil || index < 0 || index >= len(request.Profiles) || ctx.Err() != nil {
		return ""
	}
	return request.avatars.load(ctx, request.Profiles[index].ID)
}

// cached reads only finished work so saving never waits for an avatar.
func (a *authlibAvatars) cached(id string) string {
	if a == nil {
		return ""
	}
	a.mu.Lock()
	entry := a.loads[id]
	a.mu.Unlock()
	if entry == nil {
		return ""
	}
	select {
	case <-entry.done:
		return entry.value
	default:
		return ""
	}
}

func (a *authlibAvatars) load(ctx context.Context, id string) string {
	a.mu.Lock()
	entry := a.loads[id]
	if entry == nil {
		entry = &avatarLoad{done: make(chan struct{})}
		a.loads[id] = entry
		go a.fetch(id, entry)
	}
	a.mu.Unlock()
	select {
	case <-ctx.Done():
		return ""
	case <-a.ctx.Done():
		return ""
	case <-entry.done:
		return entry.value
	}
}

func (a *authlibAvatars) fetch(id string, entry *avatarLoad) {
	defer close(entry.done)
	select {
	case <-a.ctx.Done():
		return
	case a.slots <- struct{}{}:
		defer func() { <-a.slots }()
	}
	if a.ctx.Err() == nil {
		entry.value = a.server.ProfileAvatar(a.ctx, id)
	}
}
