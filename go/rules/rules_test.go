package rules_test

import (
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/thalmesh/thalmesh-messaging/go/rules"
)

type fixture struct {
	Constants struct {
		Skew            int64 `json:"skew"`
		DefaultLifetime int64 `json:"default_lifetime"`
		SeenWindow      int64 `json:"seen_window"`
		GapWait         int64 `json:"gap_wait"`
	} `json:"constants"`
	Expiry []struct {
		Sent, Expires, Now int64
		Expired            bool
	} `json:"expiry"`
	SeenKey []struct {
		Node          string `json:"node"`
		EnvelopeIDHex string `json:"envelope_id_hex"`
		Want          string `json:"want"`
	} `json:"seen_key"`
	SignatureInput []struct {
		BodyHex string `json:"body_hex"`
		WantHex string `json:"want_hex"`
	} `json:"signature_input"`
	Lanes []struct {
		Name  string `json:"name"`
		Floor uint64 `json:"floor"`
		Steps []step `json:"steps"`
	} `json:"lanes"`
}

type step struct {
	Op       string `json:"op"`
	Seq      uint64 `json:"seq"`
	At       int64  `json:"at"`
	Deadline int64  `json:"deadline"`
	Want     struct {
		Deliver []uint64    `json:"deliver"`
		Skip    [][2]uint64 `json:"skip"`
		Reject  string      `json:"reject"`
	} `json:"want"`
}

func load(t *testing.T) fixture {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "rules.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestConstants(t *testing.T) {
	c := load(t).Constants
	got := [4]int64{rules.Skew, rules.DefaultLifetime, rules.SeenWindow, rules.GapWait}
	want := [4]int64{c.Skew, c.DefaultLifetime, c.SeenWindow, c.GapWait}
	if got != want {
		t.Fatalf("constants %v, fixture %v", got, want)
	}
}

func TestExpiry(t *testing.T) {
	for _, c := range load(t).Expiry {
		if got := rules.Expired(c.Sent, c.Expires, c.Now); got != c.Expired {
			t.Errorf("Expired(%d, %d, %d) = %v", c.Sent, c.Expires, c.Now, got)
		}
	}
}

func TestSeenKeyAndSignatureInput(t *testing.T) {
	f := load(t)
	for _, c := range f.SeenKey {
		id, _ := hex.DecodeString(c.EnvelopeIDHex)
		if got := rules.SeenKey(c.Node, id); got != c.Want {
			t.Errorf("SeenKey = %q, want %q", got, c.Want)
		}
	}
	for _, c := range f.SignatureInput {
		body, _ := hex.DecodeString(c.BodyHex)
		if got := hex.EncodeToString(rules.SignatureInput(body)); got != c.WantHex {
			t.Errorf("SignatureInput(%s) = %s, want %s", c.BodyHex, got, c.WantHex)
		}
	}
}

func TestLanes(t *testing.T) {
	for _, lane := range load(t).Lanes {
		t.Run(lane.Name, func(t *testing.T) {
			l := rules.NewLane(lane.Floor)
			for i, s := range lane.Steps {
				var r rules.Result
				if s.Op == "offer" {
					r = l.Offer(s.Seq, s.Deadline, s.At)
				} else {
					r = l.Tick(s.At)
				}
				checkStep(t, i, s, r)
			}
		})
	}
}

func checkStep(t *testing.T, i int, s step, r rules.Result) {
	t.Helper()
	skip := [][2]uint64{}
	for _, g := range r.Skip {
		skip = append(skip, [2]uint64{g.From, g.To})
	}
	deliver := append([]uint64{}, r.Deliver...)
	if r.Reject != s.Want.Reject || !reflect.DeepEqual(deliver, s.Want.Deliver) || !reflect.DeepEqual(skip, s.Want.Skip) {
		t.Fatalf("step %d (%s %d @%d): got reject=%q deliver=%v skip=%v, want reject=%q deliver=%v skip=%v",
			i, s.Op, s.Seq, s.At, r.Reject, deliver, skip, s.Want.Reject, s.Want.Deliver, s.Want.Skip)
	}
}
