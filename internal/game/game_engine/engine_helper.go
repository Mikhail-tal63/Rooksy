package game

import (
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	"github.com/Mikhail-Tal63/Rooksy/internal/game/game_errors"
	gamehelpers "github.com/Mikhail-Tal63/Rooksy/internal/game/game_helpers"
	gamevalidate "github.com/Mikhail-Tal63/Rooksy/internal/game/game_validate"
)

func ValidateMove(fen, newfen Fen) (bool, error) {

	castileString, err := gamehelpers.CheckIfMoveIsCastil(fen, newfen)
	if err != nil {
		return false, err
	}
	if castileString != "" {
		legal, err := gamevalidate.ValidateCastiling(fen, castileString)
		if err != nil {
			return false, err
		}
		if legal {
			return true, nil
		}
		return false, nil
	}
	move, err := gamehelpers.LocateMove(&fen, &newfen)
	if err != nil {
		return false, err
	}

	switch fen.Board[move.From.File][move.From.Rank].Type {
	case Pawn:
		return gamevalidate.ValidatePawnMove(&fen, &newfen)
	case Knight:
		return gamevalidate.ValidateKnightMove(&fen, &newfen)
	case Bishop:
		return gamevalidate.ValidateBishopMove(&fen, &newfen)
	case Rook:
		return gamevalidate.ValidateRookMove(&fen, &newfen)
	case Queen:
		return gamevalidate.ValidateQueenMove(&fen, &newfen)
	case King:
		return gamevalidate.ValidateKingMove(&fen, &newfen)
	default:
		return false, game_errors.ErrInvalidPiece
	}
}
