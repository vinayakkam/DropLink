package webrtc

import (
	"context"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/vinayakkam/droplink/internal/contract"
	"github.com/vinayakkam/droplink/internal/signal"
)

// When the hub drops the room for good, the transport must forget it and
// tell the UI, instead of showing a dead code forever.
func TestLostRoomIsReported(t *testing.T) {
	reg := signal.NewRegistry(signal.Limits{Idle: time.Millisecond})
	hub := httptest.NewServer(signal.NewServer(reg))
	defer hub.Close()

	c := signal.New("ws" + strings.TrimPrefix(hub.URL, "http") + "/ws")
	c.Backoff = []time.Duration{10 * time.Millisecond}
	tr := New(contract.Peer{ID: id('a'), Name: "Alpha"}, c, opts())
	defer tr.Close()

	lost := make(chan string, 4)
	tr.OnMembersChange(func(code string, _ []contract.Peer) {
		if code == "" {
			lost <- code
		}
	})
	code, err := tr.JoinRoom(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if tr.RoomCode() != code {
		t.Fatalf("RoomCode = %q, want %q", tr.RoomCode(), code)
	}
	time.Sleep(5 * time.Millisecond)
	reg.Sweep() // the hub closes the room: reconnects get "no such room"

	select {
	case <-lost:
	case <-time.After(5 * time.Second):
		t.Fatal("lost room was not reported")
	}
	if tr.RoomCode() != "" || tr.RoomMembers() != nil {
		t.Fatalf("still in room %q", tr.RoomCode())
	}
}

func TestProfileAppliesToNextRoom(t *testing.T) {
	reg := signal.NewRegistry(signal.Limits{})
	hub := httptest.NewServer(signal.NewServer(reg))
	defer hub.Close()
	url := "ws" + strings.TrimPrefix(hub.URL, "http") + "/ws"

	a := New(contract.Peer{ID: id('a'), Name: "old"}, signal.New(url), opts())
	defer a.Close()
	b := New(contract.Peer{ID: id('b'), Name: "Beta"}, signal.New(url), opts())
	defer b.Close()
	a.SetProfile("Nova", 3)
	code, err := a.JoinRoom(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.JoinRoom(context.Background(), code); err != nil {
		t.Fatal(err)
	}
	for _, m := range b.RoomMembers() {
		if m.ID == id('a') && (m.Name != "Nova" || m.Avatar != 3) {
			t.Fatalf("b sees %+v", m)
		}
	}
}

func TestUnreachableHubSaysWhatToDo(t *testing.T) {
	c := signal.New("ws://127.0.0.1:1/ws")
	_, err := c.Join(context.Background(), "", contract.Peer{ID: id('a')})
	if err == nil || !strings.Contains(err.Error(), "ROOMS HUB") || strings.Contains(err.Error(), string(id('a'))) {
		t.Fatalf("err = %v", err)
	}
}
