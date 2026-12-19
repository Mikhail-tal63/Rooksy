package gameclock

import "github.com/Mikhail-Tal63/Rooksy/internal/game/game_errors"

type ClockEngine struct {
	Clock Clock
}

func NewClockEngine(clock Clock) *ClockEngine {
	return &ClockEngine{
		Clock: clock,
	}
}

func (c *ClockEngine) CreateClock(clock CreateClockPayload) (*Clock, error) {

	if clock.WhiteTime <= 0 || clock.BlackTime <= 0 {
		return nil, game_errors.ErrInvalidTimeControl
	}
	if clock.Increment < 0 {
		return nil, game_errors.ErrInvalidIncrement
	}
	if clock.TurnStartedAt.IsZero() {
		return nil, game_errors.ErrInvalidStartTime
	}

	return &Clock{
		WhiteTime:     clock.WhiteTime,
		BlackTime:     clock.BlackTime,
		Increment:     clock.Increment,
		ActiveColor:   0,
		TurnStartedAt: clock.TurnStartedAt,
	}, nil
}
