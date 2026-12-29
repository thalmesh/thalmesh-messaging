package subjects_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/thalmesh/thalmesh-messaging/go/subjects"
)

type fixture struct {
	Valid []struct {
		Fn       string            `json:"fn"`
		Args     map[string]string `json:"args"`
		Want     string            `json:"want"`
		WantList []string          `json:"want_list"`
	} `json:"valid"`
	Invalid     []tokenCase `json:"invalid"`
	ValidTokens []tokenCase `json:"valid_tokens"`
}

type tokenCase struct {
	Token string `json:"token"`
	Value string `json:"value"`
}

func load(t *testing.T) fixture {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "subjects.json"))
	if err != nil {
		t.Fatal(err)
	}
	var f fixture
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func build(fn string, a map[string]string) ([]string, error) {
	one := func(s string, err error) ([]string, error) { return []string{s}, err }
	switch fn {
	case "local_out":
		return one(subjects.LocalOut(a["scope"], a["kind"]))
	case "local_out_all":
		return one(subjects.LocalOutAll(a["scope"]))
	case "local_in":
		return one(subjects.LocalIn(a["scope"], a["kind"]))
	case "local_in_all":
		return one(subjects.LocalInAll(a["scope"]))
	case "local_ctl_envelope_get":
		return one(subjects.LocalCtlEnvelopeGet, nil)
	case "local_ctl_roster_get":
		return one(subjects.LocalCtlRosterGet, nil)
	case "local_ctl_status":
		return one(subjects.LocalCtlStatus, nil)
	case "local_ctl_lease_get":
		return one(subjects.LocalCtlLeaseGet, nil)
	case "local_ctl_role_hold":
		return one(subjects.LocalCtlRoleHold(a["scope"], a["role"]))
	case "local_evt_delivery":
		return one(subjects.LocalEvtDelivery(a["scope"]))
	case "node_mailbox":
		return one(subjects.NodeMailbox(a["scope"], a["mailbox"]))
	case "role_mailbox":
		return one(subjects.RoleMailbox(a["scope"], a["role"]))
	case "mail_subjects":
		return subjects.MailSubjects(a["scope"])
	case "hub_roster_put":
		return one(subjects.HubRosterPut(a["scope"]))
	case "hub_roster_get":
		return one(subjects.HubRosterGet(a["scope"]))
	case "hub_roster_watch":
		return one(subjects.HubRosterWatch(a["scope"]))
	case "hub_lease_put":
		return one(subjects.HubLeasePut(a["scope"]))
	case "hub_lease_get":
		return one(subjects.HubLeaseGet(a["scope"]))
	}
	return nil, os.ErrInvalid
}

func validate(token, value string) error {
	switch token {
	case "scope":
		return subjects.ValidateScope(value)
	case "mailbox":
		return subjects.ValidateMailbox(value)
	case "role":
		return subjects.ValidateRole(value)
	case "kind":
		return subjects.ValidateKind(value)
	}
	return os.ErrInvalid
}

func TestBuilders(t *testing.T) {
	for _, c := range load(t).Valid {
		got, err := build(c.Fn, c.Args)
		if err != nil {
			t.Fatalf("%s(%v): %v", c.Fn, c.Args, err)
		}
		want := c.WantList
		if want == nil {
			want = []string{c.Want}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("%s(%v) = %v, want %v", c.Fn, c.Args, got, want)
		}
	}
}

func TestTokens(t *testing.T) {
	f := load(t)
	for _, c := range f.Invalid {
		if validate(c.Token, c.Value) == nil {
			t.Errorf("%s %q accepted, want rejected", c.Token, c.Value)
		}
	}
	for _, c := range f.ValidTokens {
		if err := validate(c.Token, c.Value); err != nil {
			t.Errorf("%s %q rejected: %v", c.Token, c.Value, err)
		}
	}
	if _, err := subjects.NodeMailbox("local", "k3q9z7m2x5w8r4t6"); err == nil {
		t.Error("builder accepted the reserved scope local")
	}
}
