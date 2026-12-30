package rules

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"unicode/utf8"

	"github.com/thalmesh/thalmesh-messaging/go/subjects"
)

// jobContext prefixes the hashed bytes, so a derived job id can never equal a
// hash made for another purpose.
const jobContext = "thalmesh.dispatch.v1.job\x00"

// DerivedJobID is the Order.job_id of a job that has a unique key outside the
// mesh (see "Jobs" in dispatch.proto): every scheduler that hears of the job
// arrives at the same one. The key begins with the name of its source and
// keeps its own parts apart.
func DerivedJobID(scope, key string) (string, error) {
	if err := subjects.ValidateScope(scope); err != nil {
		return "", err
	}
	if key == "" || !utf8.ValidString(key) {
		return "", errors.New("derived job id: the key is empty or not UTF-8")
	}
	sum := sha256.Sum256([]byte(jobContext + scope + "\x00" + key))
	return hex.EncodeToString(sum[:16]), nil
}
