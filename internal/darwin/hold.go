//go:build darwin && !ios

package darwin

import (
	"time"

	"github.com/egoist/mygo/internal/platform"
)

// holdMax is the longest a frame is put off, however often it is held again
// meanwhile: two refreshes at 120 Hz.
const holdMax = 16 * time.Millisecond

var _ platform.HoldSurface = (*surface)(nil)

// HoldFrames implements platform.HoldSurface.
func (s *surface) HoldFrames(held func() bool) { s.hold = held }

// ReleaseFrames implements platform.HoldSurface.
func (s *surface) ReleaseFrames() {
	if !s.heldAt.IsZero() {
		s.RequestFrame()
	}
}

// overdue reports whether a frame put off was let go of after the refresh it
// was for, as the one drawn last is a refresh old: waiting for the next would
// show it one later than need be. One put off for holdMax and still held waits
// for a refresh, as it shows a state half built.
func (s *surface) overdue(now time.Time, refresh time.Duration) bool {
	return !s.heldAt.IsZero() && (s.hold == nil || !s.hold()) && now.Sub(s.lastFrame) >= refresh
}

// putOff reports whether the frame about to be asked for or drawn waits for
// ReleaseFrames. It is asked before the frame counts as drawn (lastFrame): the
// one drawn once let go would otherwise be paced to the display's refresh.
func (s *surface) putOff() bool {
	if s.hold == nil || !s.hold() {
		return false
	}
	if s.heldAt.IsZero() {
		s.heldAt = time.Now()
		time.AfterFunc(holdMax, func() { s.w.b.post(s.ReleaseFrames) })
	}
	return time.Since(s.heldAt) < holdMax
}
