package kinds_test

import (
	"errors"
	"testing"

	"github.com/thalmesh/thalmesh-messaging/go/kinds"
	appv1 "github.com/thalmesh/thalmesh-messaging/go/thalmeshappv1"
	v1 "github.com/thalmesh/thalmesh-messaging/go/thalmeshv1"
)

func TestEveryKindRoundTrips(t *testing.T) {
	for _, k := range kinds.All {
		m, err := kinds.New(k)
		if err != nil {
			t.Fatalf("New(%q): %v", k, err)
		}
		if got, ok := kinds.Of(m); !ok || got != k {
			t.Fatalf("Of(New(%q)) = %q, %v", k, got, ok)
		}
	}
}

func TestEncodeDecode(t *testing.T) {
	b := &v1.Body{}
	if err := kinds.Encode(b, &appv1.TabSay{TabId: "t-1", Text: "hi"}); err != nil {
		t.Fatal(err)
	}
	if b.GetKind() != kinds.TabSay {
		t.Fatalf("kind = %q", b.GetKind())
	}
	m, err := kinds.Decode(b)
	if err != nil {
		t.Fatal(err)
	}
	if m.(*appv1.TabSay).GetText() != "hi" {
		t.Fatalf("decoded %v", m)
	}
	if _, err := kinds.Decode(&v1.Body{Kind: "future.kind"}); !errors.Is(err, kinds.ErrUnknownKind) {
		t.Fatalf("unknown kind error = %v", err)
	}
	if err := kinds.Encode(b, &v1.Envelope{}); err == nil {
		t.Fatal("Encode accepted a non-kind message")
	}
}
