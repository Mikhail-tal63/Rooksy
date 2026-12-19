package gameclock

import (
	"time"

	gameDTO "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	"github.com/Mikhail-Tal63/Rooksy/internal/game/game_errors"
)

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

func (c *ClockEngine) UpdateClock() error {
	now := time.Now()
	elapsed := now.Sub(c.Clock.TurnStartedAt)
	var remaining *time.Duration
	switch c.Clock.ActiveColor {
	case gameDTO.White:
		remaining = &c.Clock.WhiteTime

	case gameDTO.Black:
		remaining = &c.Clock.BlackTime
	default:
		return game_errors.ErrInvalidActiveColor
	}
	*remaining -= elapsed
	if *remaining <= 0 {
		*remaining = 0
		return game_errors.ErrTimeExpired
	}
	*remaining += c.Clock.Increment
	c.Clock.TurnStartedAt = now
	c.Clock.ActiveColor ^= 1
	return nil
}
func (c *ClockEngine) RemainingTime() time.Duration {
	elapsed := time.Since(c.Clock.TurnStartedAt)

	switch c.Clock.ActiveColor {
	case gameDTO.White:
		return max(0, c.Clock.WhiteTime-elapsed)

	case gameDTO.Black:
		return max(0, c.Clock.BlackTime-elapsed)
	}

	return 0
}
