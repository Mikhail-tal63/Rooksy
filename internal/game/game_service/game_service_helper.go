package gameservice

import (
	"time"

	database "github.com/Mikhail-Tal63/Rooksy/database/db"
	gameDTO "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	gameclock "github.com/Mikhail-Tal63/Rooksy/internal/game/game_clock"
)

func CreateClock(oldgame database.Game, fen gameDTO.Fen) (*gameclock.ClockEngine, error) {
	clockpayload := gameclock.CreateClockPayload{
		WhiteTime:     time.Duration(oldgame.WhiteTimeMs),
		BlackTime:     time.Duration(oldgame.BlackTimeMs),
		Increment:     time.Duration(oldgame.IncrementMs),
		ActiveColor:   fen.ActiveColor ^ 1,
		TurnStartedAt: oldgame.TurnStartedAt.Time,
	}
	clock, err := gameclock.CreateClock(clockpayload)
	if err != nil {
		return nil, err
	}

	clockEngine := gameclock.NewClockEngine(*clock)
	return clockEngine, nil
}
