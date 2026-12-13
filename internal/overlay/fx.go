package overlay

import (
	"encoding/json"
	"errors"
	"sort"
	"sync"
	"time"
)

const FXTimeout = 30 * time.Second

type FXEvent struct {
	ID      uint64 `json:"id"`
	Payload any    `json:"payload"`
}
type FXSession struct {
	ModuleID  string    `json:"moduleId"`
	Token     uint64    `json:"token"`
	LastEvent uint64    `json:"lastEvent"`
	Events    []FXEvent `json:"events"`
	Deadline  time.Time `json:"-"`
}

// Zero-value ready; acknowledged events release payload memory, not the lease.
type FXQueue struct {
	mu       sync.Mutex
	serial   uint64
	sessions map[string]FXSession
}

func (q *FXQueue) Push(id string, payload any, now time.Time) error {
	data, err := json.Marshal(payload)
	if err != nil || len(data) > 65536 {
		return errors.New("FX payload must be JSON up to 64 KiB")
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.sessions == nil {
		q.sessions = map[string]FXSession{}
	}
	s, exists := q.sessions[id]
	if !exists && len(q.sessions) >= 32 {
		return errors.New("too many active FX modules")
	}
	count := 0
	for _, session := range q.sessions {
		count += len(session.Events)
	}
	if count >= 128 || len(s.Events) >= 32 {
		return errors.New("FX delivery queue is full")
	}
	q.serial++
	if !exists {
		s = FXSession{ModuleID: id, Token: q.serial, Events: []FXEvent{}}
	}
	s.LastEvent = q.serial
	s.Deadline = now.Add(FXTimeout)
	s.Events = append(s.Events, FXEvent{ID: q.serial, Payload: json.RawMessage(data)})
	q.sessions[id] = s
	return nil
}
func (q *FXQueue) Snapshot() []FXSession {
	q.mu.Lock()
	defer q.mu.Unlock()
	out := make([]FXSession, 0, len(q.sessions))
	for _, s := range q.sessions {
		events := make([]FXEvent, len(s.Events))
		for i, e := range s.Events {
			events[i] = FXEvent{ID: e.ID, Payload: append(json.RawMessage(nil), e.Payload.(json.RawMessage)...)}
		}
		s.Events = events
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ModuleID < out[j].ModuleID })
	return out
}
func (q *FXQueue) Ack(id string, token, through uint64) {
	q.mu.Lock()
	defer q.mu.Unlock()
	s, ok := q.sessions[id]
	if !ok || s.Token != token {
		return
	}
	pending := []FXEvent{}
	for _, e := range s.Events {
		if e.ID > through {
			pending = append(pending, e)
		}
	}
	s.Events = pending
	q.sessions[id] = s
}
func (q *FXQueue) Done(id string, token, through uint64) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	s, ok := q.sessions[id]
	if !ok || s.Token != token || through < s.LastEvent {
		return false
	}
	delete(q.sessions, id)
	return true
}
func (q *FXQueue) Expire(now time.Time) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	changed := false
	for id, s := range q.sessions {
		if !s.Deadline.After(now) {
			delete(q.sessions, id)
			changed = true
		}
	}
	return changed
}
func (q *FXQueue) NextDeadline() time.Time {
	q.mu.Lock()
	defer q.mu.Unlock()
	var next time.Time
	for _, s := range q.sessions {
		if next.IsZero() || s.Deadline.Before(next) {
			next = s.Deadline
		}
	}
	return next
}

// Remove cancels any queued effect lease for an uninstalled module.
func (q *FXQueue) Remove(id string) { q.mu.Lock(); defer q.mu.Unlock(); delete(q.sessions, id) }
