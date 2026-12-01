package discordgo

import (
	"reflect"
	"testing"

	"github.com/coder/websocket"
)

func TestDispatchObserver(t *testing.T) {
	session, err := New("synthetic-token")
	if err != nil {
		t.Fatal(err)
	}
	var calls []string
	session.EventHandler = func(event any) {
		switch event.(type) {
		case *Ready:
			calls = append(calls, "ready handler")
		case *PresenceUpdate:
			calls = append(calls, "presence handler")
		case *MessageCreate:
			calls = append(calls, "message handler")
		}
	}
	session.DispatchObserver = func(event *Event) {
		calls = append(calls, event.Type)
		if event.Sequence <= 0 {
			t.Error("missing gateway sequence")
		}
	}
	for _, frame := range []string{
		`{"op":0,"s":1,"t":"READY","d":{"user":{"id":"1"},"presences":[{"user":{"id":"2"},"status":"idle"}]}}`,
		`{"op":0,"s":2,"t":"PRESENCE_UPDATE","d":{"user":{"id":"2"},"status":"online","activities":[]}}`,
		`{"op":0,"s":3,"t":"RELATIONSHIP_ADD","d":{"id":"2","type":1}}`,
		`{"op":0,"s":4,"t":"MESSAGE_CREATE","d":{"id":"3","channel_id":"4"}}`,
	} {
		if _, err := session.onEvent(websocket.MessageText, []byte(frame), false); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"ready handler", "READY", "presence handler", "PRESENCE_UPDATE", "RELATIONSHIP_ADD", "message handler", "MESSAGE_CREATE"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("got %v, want %v", calls, want)
	}
}
