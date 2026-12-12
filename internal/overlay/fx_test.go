package overlay

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestFXQueueDeliveryAndStaleCompletion(t *testing.T) {
	var q FXQueue
	now := time.Now()
	payload := map[string]any{"effect": "jackpot"}
	if err := q.Push("slots", payload, now); err != nil {
		t.Fatal(err)
	}
	payload["effect"] = "changed"
	first := q.Snapshot()[0]
	if string(first.Events[0].Payload.(json.RawMessage)) != `{"effect":"jackpot"}` {
		t.Fatal("payload not copied")
	}
	first.Events[0].Payload.(json.RawMessage)[0] = '!'
	if q.Snapshot()[0].Events[0].Payload.(json.RawMessage)[0] != '{' {
		t.Fatal("snapshot aliases queue")
	}
	q.Ack("slots", first.Token+1, first.LastEvent)
	if len(q.Snapshot()[0].Events) != 1 {
		t.Fatal("wrong generation acknowledged")
	}
	q.Ack("slots", first.Token, first.LastEvent)
	if len(q.Snapshot()[0].Events) != 0 {
		t.Fatal("payload not released")
	}
	if q.NextDeadline() != now.Add(FXTimeout) {
		t.Fatal("ack changed lease")
	}
	if err := q.Push("slots", 2, now.Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	second := q.Snapshot()[0]
	if second.Token != first.Token || second.LastEvent <= first.LastEvent {
		t.Fatal("ordering lost")
	}
	if q.Done("slots", first.Token, first.LastEvent) {
		t.Fatal("old completion dropped new event")
	}
	if q.Expire(now.Add(FXTimeout)) {
		t.Fatal("new event did not renew deadline")
	}
	if !q.Done("slots", second.Token, second.LastEvent) || len(q.Snapshot()) != 0 {
		t.Fatal("completion retained lease")
	}
	_ = q.Push("slots", nil, now)
	if q.Done("slots", second.Token, ^uint64(0)) {
		t.Fatal("old iframe completed a new lease")
	}
	if !q.Expire(now.Add(FXTimeout)) || !q.NextDeadline().IsZero() {
		t.Fatal("timeout did not clear lease")
	}
}

func TestFXQueueLimits(t *testing.T) {
	var q FXQueue
	now := time.Now()
	if q.Push("a", strings.Repeat("x", 65536), now) == nil || q.Push("a", func() {}, now) == nil {
		t.Fatal("invalid payload accepted")
	}
	for i := 0; i < 32; i++ {
		if err := q.Push("a", i, now); err != nil {
			t.Fatal(err)
		}
	}
	if q.Push("a", 33, now) == nil {
		t.Fatal("per-module queue unlimited")
	}
	for i := 0; i < 3; i++ {
		for j := 0; j < 32; j++ {
			if err := q.Push(fmt.Sprint(i), nil, now); err != nil {
				t.Fatal(err)
			}
		}
	}
	if q.Push("overflow", nil, now) == nil {
		t.Fatal("global queue unlimited")
	}
	q.Expire(now.Add(FXTimeout))
	for i := 0; i < 32; i++ {
		if err := q.Push(fmt.Sprint(i), nil, now); err != nil {
			t.Fatal(err)
		}
	}
	if q.Push("overflow", nil, now) == nil {
		t.Fatal("active module limit ignored")
	}
}
