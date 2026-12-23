package gameservice

import (
	"time"

	database "github.com/Mikhail-Tal63/Rooksy/database/db"
	gameDTO "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	gameclock "github.com/Mikhail-Tal63/Rooksy/internal/game/game_clock"
	gamehelpers "github.com/Mikhail-Tal63/Rooksy/internal/game/game_helpers"
)

func CreateClock(oldgame database.Game, fen gameDTO.Fen) (*gameclock.Clock, error) {
	clockpayload := gameclock.CreateClockPayload{
		WhiteTime:     time.Duration(oldgame.WhiteTimeMs) * time.Millisecond,
		BlackTime:     time.Duration(oldgame.BlackTimeMs) * time.Millisecond,
		Increment:     time.Duration(oldgame.IncrementMs) * time.Millisecond,
		ActiveColor:   fen.ActiveColor ^ 1,
		TurnStartedAt: oldgame.TurnStartedAt.Time,
	}
	clock, err := gameclock.CreateClock(clockpayload)
	if err != nil {
		return nil, err
	}

	clockEngine := gameclock.NewClockEngine(*clock)
	clockEngine.UpdateClock()
	return &clockEngine.Clock, nil
}
func GetStrinfyedMoves(move *gameDTO.Move) (string, string, error) {
	from, err := gamehelpers.ParseMoveToString(move.From)
	if err != nil {
		return "", "", err
	}
	to, err := gamehelpers.ParseMoveToString(move.To)
	if err != nil {
		return "", "", err
	}
	return from, to, nil
}
