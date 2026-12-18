package game

import (
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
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
		return false, err
	}
}

func DetectEnPassant(fen Fen, move Move) (string, error) {

	file := move.From.File
	rank := move.From.Rank
	color := fen.Board[file][rank].Color
	if fen.Board[file][rank].Type != Pawn {
		return "", nil
	}
	diff := move.To.File - file
	if diff != 2 && diff != -2 {
		return "", nil
	}
	enpassant := Position{File: (file + move.To.File) / 2, Rank: rank}
	if rank < 7 && fen.Board[move.To.File][move.To.Rank+1].Color == color^1 && fen.Board[move.To.File][move.To.Rank+1].Type == Pawn {
		return gamehelpers.ParseToStringEnPassant(enpassant)
	}
	if rank > 0 && fen.Board[move.To.File][move.To.Rank-1].Color == color^1 && fen.Board[move.To.File][move.To.Rank-1].Type == Pawn {
		return gamehelpers.ParseToStringEnPassant(enpassant)
	}
	return "", nil
}
func MockFEN(NewBoard [8][8]Piece) Fen {
	fen := Fen{
		Board: NewBoard,
	}
	return fen
}
