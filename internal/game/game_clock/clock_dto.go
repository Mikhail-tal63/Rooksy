package gameclock

import (
	"time"

	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
)

type Clock struct {
	WhiteTime time.Duration
	BlackTime time.Duration

	Increment time.Duration

	ActiveColor   Colors
	TurnStartedAt time.Time
}
type CreateClockPayload struct {
	WhiteTime     time.Duration
	BlackTime     time.Duration
	Increment     time.Duration
	ActiveColor   Colors
	TurnStartedAt time.Time
}
type UpdateClockPayload struct {
	StartTime   time.Time
	ActiveColor Colors
}
