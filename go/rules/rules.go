// Package rules holds the receiver rules of thalmesh that are plain
// computation (see the comment on Envelope in envelope.proto): expiry, the
// dedup key, the signature input and the ordered-lane tracker. It does no
// I/O and keeps no clock; callers pass unix milliseconds.
package rules

import (
	"encoding/hex"
	"math"
)

// Times in milliseconds.
const (
	// Skew is the clock skew allowed when checking expiry.
	Skew int64 = 2 * 60 * 1000
	// DefaultLifetime applies when Body.expires_at_unix_ms is 0.
	DefaultLifetime int64 = 7 * 24 * 60 * 60 * 1000
	// SeenWindow is how long (node, envelope_id) and lane floors are kept:
	// the 8-day epoch-key life plus a day.
	SeenWindow int64 = 9 * 24 * 60 * 60 * 1000
	// GapWait is the longest an ordered lane waits for a missing seq.
	GapWait int64 = 60 * 1000
)

// signatureContext prefixes the signed bytes, so a signature over a Body
// can never pass for one over another record type.
var signatureContext = []byte("thalmesh.v1.SignedBody\x00")

// Deadline is the moment an envelope expires: expiresAt, capped at sentAt
// plus DefaultLifetime; that cap alone when expiresAt is 0. The cap keeps
// every deadline inside the seen window, so an envelope whose seen entry has
// aged out is always expired too. A later expiresAt is clamped, not
// rejected.
func Deadline(sentAt, expiresAt int64) int64 {
	limit := sentAt + DefaultLifetime
	if sentAt > math.MaxInt64-DefaultLifetime {
		limit = math.MaxInt64 // saturate: a hostile sent_at must not wrap
	}
	if expiresAt != 0 && expiresAt < limit {
		return expiresAt
	}
	return limit
}

// Expired reports whether an envelope is past its deadline plus Skew.
func Expired(sentAt, expiresAt, now int64) bool {
	d := Deadline(sentAt, expiresAt)
	if d > math.MaxInt64-Skew {
		return false
	}
	return now > d+Skew
}

// SeenKey is the INBOX dedup key for an envelope: "<node>/<hex envelope_id>".
func SeenKey(node string, envelopeID []byte) string {
	return node + "/" + hex.EncodeToString(envelopeID)
}

// SignatureInput is what the sender signs and the receiver verifies:
// "thalmesh.v1.SignedBody" || 0x00 || body.
func SignatureInput(body []byte) []byte {
	out := make([]byte, 0, len(signatureContext)+len(body))
	out = append(out, signatureContext...)
	return append(out, body...)
}
