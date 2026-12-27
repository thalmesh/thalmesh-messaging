package kinds

import (
	"errors"
	"fmt"

	"google.golang.org/protobuf/proto"

	thalmeshv1 "github.com/thalmesh/thalmesh-messaging/go/thalmeshv1"
)

// ErrUnknownKind reports a kind this version does not know. A receiver files,
// acks and counts such a Body; it does not fail on it.
var ErrUnknownKind = errors.New("kinds: unknown kind")

// Decode parses b's payload as the message type its kind names.
func Decode(b *thalmeshv1.Body) (proto.Message, error) {
	m, err := New(b.GetKind())
	if err != nil {
		return nil, err
	}
	if err := proto.Unmarshal(b.GetPayload(), m); err != nil {
		return nil, fmt.Errorf("kinds: decode %s: %w", b.GetKind(), err)
	}
	return m, nil
}

// Encode sets b's kind and payload from m.
func Encode(b *thalmeshv1.Body, m proto.Message) error {
	kind, ok := Of(m)
	if !ok {
		return fmt.Errorf("kinds: %T is not a kind payload", m)
	}
	payload, err := proto.Marshal(m)
	if err != nil {
		return err
	}
	b.Kind = kind
	b.Payload = payload
	return nil
}
