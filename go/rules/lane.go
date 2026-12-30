package rules

import "math"

// Reject reasons returned by Lane.Offer.
const (
	RejectNoSeq      = "no_seq"
	RejectBelowFloor = "below_floor"
	RejectDuplicate  = "duplicate"
)

// Range is an inclusive run of skipped seqs.
type Range struct {
	From uint64
	To   uint64
}

// Result says what an Offer or Tick did: Reject is set when the offered
// envelope is refused; Deliver lists seqs now due in order; Skip lists the
// gaps given up on, in order, before the delivered seqs that follow them.
type Result struct {
	Reject  string
	Deliver []uint64
	Skip    []Range
}

type waiting struct {
	arrived  int64
	deadline int64
}

// Lane orders the envelopes of one ordered (scope, node, lane). The floor is the
// highest seq delivered or skipped; callers persist it with the seen window
// and pass it back to NewLane after a restart. Not safe for concurrent use.
type Lane struct {
	floor   uint64
	pending map[uint64]waiting
}

// NewLane starts a lane whose floor is the persisted floor (0 for a new lane).
func NewLane(floor uint64) *Lane {
	return &Lane{floor: floor, pending: map[uint64]waiting{}}
}

// Floor is the highest seq delivered or skipped.
func (l *Lane) Floor() uint64 {
	return l.floor
}

// Offer hands the lane an envelope that passed the other rules. deadline is
// the envelope's Deadline; now is the receiver's clock.
func (l *Lane) Offer(seq uint64, deadline, now int64) Result {
	switch {
	case seq == 0:
		return Result{Reject: RejectNoSeq}
	case seq <= l.floor:
		return Result{Reject: RejectBelowFloor}
	}
	if _, ok := l.pending[seq]; ok {
		return Result{Reject: RejectDuplicate}
	}
	l.pending[seq] = waiting{arrived: now, deadline: deadline}
	return l.Tick(now)
}

// Tick delivers what is due at now and skips gaps whose wait is over.
func (l *Lane) Tick(now int64) Result {
	var r Result
	for {
		for l.floor < math.MaxUint64 { // floor == MaxUint64 ends the lane
			if _, ok := l.pending[l.floor+1]; !ok {
				break
			}
			delete(l.pending, l.floor+1)
			l.floor++
			r.Deliver = append(r.Deliver, l.floor)
		}
		low, ok := l.lowest()
		if !ok || now < l.gapDeadline(low) {
			return r
		}
		r.Skip = append(r.Skip, Range{From: l.floor + 1, To: low - 1})
		l.floor = low - 1
	}
}

// gapDeadline is when the gap below low is given up: GapWait after low
// arrived, or earlier when an envelope waiting behind the gap expires.
func (l *Lane) gapDeadline(low uint64) int64 {
	d := l.pending[low].arrived + GapWait
	for _, w := range l.pending {
		if w.deadline < d {
			d = w.deadline
		}
	}
	return d
}

func (l *Lane) lowest() (uint64, bool) {
	var low uint64
	found := false
	for seq := range l.pending {
		if !found || seq < low {
			low, found = seq, true
		}
	}
	return low, found
}
