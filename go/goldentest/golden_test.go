// Package goldentest checks that Go decodes the golden files written by Go,
// C# and Swift (see testdata/golden/CASES.md).
package goldentest

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/thalmesh/thalmesh-messaging/go/kinds"
	v1 "github.com/thalmesh/thalmesh-messaging/go/thalmeshv1"
)

var producers = []string{"go", "csharp", "swift"}

func goldenPath(producer, name string) string {
	return filepath.Join("..", "..", "testdata", "golden", producer, name+".bin")
}

func TestMain(m *testing.M) {
	if os.Getenv("THALMESH_WRITE_GOLDEN") == "1" {
		if err := writeGolden(); err != nil {
			panic(err)
		}
	}
	os.Exit(m.Run())
}

func writeGolden() error {
	files := map[string][]byte{
		"body_unknown_kind":     unknownKindBytes(),
		"envelope_unknown_enum": unknownEnumBytes(),
	}
	for _, c := range cases() {
		data, err := proto.Marshal(c.want)
		if err != nil {
			return err
		}
		files[c.name] = data
	}
	for name, data := range files {
		path := goldenPath("go", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func TestDecodeAllProducers(t *testing.T) {
	for _, producer := range producers {
		for _, c := range cases() {
			t.Run(producer+"/"+c.name, func(t *testing.T) {
				data, err := os.ReadFile(goldenPath(producer, c.name))
				if err != nil {
					t.Fatalf("missing golden file: %v", err)
				}
				got := c.new()
				if err := proto.Unmarshal(data, got); err != nil {
					t.Fatalf("decode: %v", err)
				}
				if err := same(got, c.want); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// same compares by CASES.md rules: serialized messages inside bytes fields
// are compared decoded, never by their bytes.
func same(got, want proto.Message) error {
	switch g := got.(type) {
	case *v1.SignedBody:
		w := want.(*v1.SignedBody)
		gb, wb := &v1.Body{}, &v1.Body{}
		if err := proto.Unmarshal(g.GetBody(), gb); err != nil {
			return fmt.Errorf("decode signed body: %w", err)
		}
		if err := proto.Unmarshal(w.GetBody(), wb); err != nil {
			return err
		}
		if err := same(gb, wb); err != nil {
			return fmt.Errorf("signed body: %w", err)
		}
		g2, w2 := proto.Clone(g).(*v1.SignedBody), proto.Clone(w).(*v1.SignedBody)
		g2.Body, w2.Body = nil, nil
		return equal(g2, w2)
	case *v1.Body:
		return sameBody(g, want.(*v1.Body))
	}
	return equal(got, want)
}

func sameBody(got, want *v1.Body) error {
	gp, err := kinds.Decode(got)
	if err != nil {
		return fmt.Errorf("payload: %w", err)
	}
	wp, err := kinds.Decode(want)
	if err != nil {
		return err
	}
	if err := equal(gp, wp); err != nil {
		return fmt.Errorf("payload: %w", err)
	}
	g2, w2 := proto.Clone(got).(*v1.Body), proto.Clone(want).(*v1.Body)
	g2.Payload, w2.Payload = nil, nil
	return equal(g2, w2)
}

func equal(got, want proto.Message) error {
	if !proto.Equal(got, want) {
		return fmt.Errorf("decoded message differs:\n got  %v\n want %v", got, want)
	}
	return nil
}
