package game

import (
	"time"
)

// state represents the current state of a game
type state struct {
	width       int
	height      int
	turdCount   int
	flagsPlaced int
	started     bool
	over        bool
	won         bool
	timeStarted time.Time
}

// newState creates a new game state with the given dimensions
func newState(width, height, turdCount int) *state {
	return &state{
		width:     width,
		height:    height,
		turdCount: turdCount,
	}
}

// start marks the game as started and records the start time
func (s *state) start() {
	if !s.started {
		s.started = true
		s.timeStarted = time.Now()
	}
}

// end marks the game as over (win or lose)
func (s *state) end(won bool) {
	if !s.over {
		s.over = true
		s.won = won
	}
}

// elapsedSeconds returns the time elapsed since the game started
func (s *state) elapsedSeconds() int {
	if !s.started {
		return 0
	}
	return int(time.Since(s.timeStarted).Seconds())
}

// incrementFlags increments the flag count
func (s *state) incrementFlags() {
	s.flagsPlaced++
}

// decrementFlags decrements the flag count
func (s *state) decrementFlags() {
	s.flagsPlaced--
}
