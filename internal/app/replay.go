package app

import (
	"slices"

	"github.com/driver2000/sugoku/internal/solver"
	"github.com/driver2000/sugoku/internal/sudoku"
)

// speeds lists how many search events one animation frame replays.
var speeds = []int{1, 4, 16, 64}

const defaultSpeed = 1

// flashFrames is how many frames a touched cell stays highlighted.
const flashFrames = 4

// replay plays a recorded solver trace back on a board.
type replay struct {
	events []solver.Event
	next   int
	speed  int         // index into speeds
	start  sudoku.Grid // board when the solve began
	target sudoku.Grid
	flash  [81]uint8
	kind   [81]solver.Kind
}

// newReplay solves g and records the search. It returns the solver's error
// (ErrInvalid or ErrNoSolution) when there is nothing to animate.
func newReplay(g sudoku.Grid) (*replay, error) {
	if !g.Valid() {
		return nil, solver.ErrInvalid
	}
	events := slices.Collect(solver.Trace(g))
	target := g
	for _, e := range events {
		apply(&target, e)
	}
	// The trace ends on the solution, or with every placement undone.
	if !target.Full() {
		return nil, solver.ErrNoSolution
	}
	return &replay{events: events, speed: defaultSpeed, start: g, target: target}, nil
}

// apply puts event e on cur.
func apply(cur *sudoku.Grid, e solver.Event) {
	if e.Kind == solver.Place {
		cur[e.Pos] = e.Val
	} else {
		cur[e.Pos] = 0
	}
}

func (r *replay) faster() { r.speed = min(r.speed+1, len(speeds)-1) }
func (r *replay) slower() { r.speed = max(r.speed-1, 0) }

// done reports whether every event has been played.
func (r *replay) done() bool { return r.next >= len(r.events) }

// advance plays one frame onto cur: it fades older flashes, then applies the
// next batch of events.
func (r *replay) advance(cur *sudoku.Grid) {
	for i := range r.flash {
		if r.flash[i] > 0 {
			r.flash[i]--
		}
	}
	for range speeds[r.speed] {
		if r.done() {
			return
		}
		e := r.events[r.next]
		r.next++
		apply(cur, e)
		r.flash[e.Pos] = flashFrames
		r.kind[e.Pos] = e.Kind
	}
}

// finish jumps to the solved board and returns the cells the machine filled.
func (r *replay) finish(cur *sudoku.Grid) (machine sudoku.Grid) {
	for p := range sudoku.Pos(81) {
		if r.start[p] == 0 {
			machine[p] = r.target[p]
		}
	}
	*cur = r.target
	return machine
}
