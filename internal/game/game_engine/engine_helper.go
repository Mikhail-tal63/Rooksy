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
		return "-", nil
	}
	diff := move.To.File - file
	if diff != 2 && diff != -2 {
		return "-", nil
	}
	enpassant := Position{File: (file + move.To.File) / 2, Rank: rank}
	if rank < 7 && fen.Board[move.To.File][move.To.Rank+1].Color == color^1 && fen.Board[move.To.File][move.To.Rank+1].Type == Pawn {
		return gamehelpers.ParseToStringEnPassant(enpassant)
	}
	if rank > 0 && fen.Board[move.To.File][move.To.Rank-1].Color == color^1 && fen.Board[move.To.File][move.To.Rank-1].Type == Pawn {
		return gamehelpers.ParseToStringEnPassant(enpassant)
	}
	return "-", nil
}

func UpDateCastilingState(casString string, move *Move, fen Fen) (CastlingRights, error) {

	var whiteKingSide, whiteQueenSide, blackKingSide, blackQueenSide bool
	whiteQueenSide = fen.Castling.WhiteQueenSide
	whiteKingSide = fen.Castling.WhiteKingSide
	blackKingSide = fen.Castling.BlackKingSide
	blackQueenSide = fen.Castling.BlackQueenSide
	if casString != "" {
		if casString == "Q" || casString == "K" {

			whiteKingSide = false
			whiteQueenSide = false
			NewCastil := CastlingRights{
				WhiteQueenSide: whiteQueenSide,
				WhiteKingSide:  whiteKingSide,
				BlackKingSide:  blackKingSide,
				BlackQueenSide: blackQueenSide,
			}
			return NewCastil, nil
		} else {
			blackKingSide = false
			blackQueenSide = false
			NewCastil := CastlingRights{
				WhiteQueenSide: whiteQueenSide,
				WhiteKingSide:  whiteKingSide,
				BlackKingSide:  blackKingSide,
				BlackQueenSide: blackQueenSide,
			}
			return NewCastil, nil
		}
	}
	sqr := fen.Board[move.From.File][move.From.Rank]
	file := move.From.File
	rank := move.From.Rank
	cas := fen.Castling

	if sqr.Color == White {

		if (move.To.File == 7 && move.To.Rank == 7) && cas.BlackQueenSide {
			blackKingSide = false
		}

		if (move.To.File == 7 && move.To.Rank == 0) && cas.BlackQueenSide {

			blackQueenSide = false
		}
		if (file == 0 && rank == 4) && (cas.WhiteKingSide || cas.WhiteQueenSide) {
			whiteKingSide = false
			whiteQueenSide = false
		} else {
			if (file == 0 && rank == 7) && cas.WhiteKingSide {
				whiteKingSide = false
			}
			if (file == 0 && rank == 0) && cas.WhiteQueenSide {
				whiteQueenSide = false
			}
		}

	} else {
		if (move.To.File == 0 && move.To.Rank == 7) && cas.WhiteKingSide {
			whiteKingSide = false
		}
		if (move.To.File == 0 && move.To.Rank == 0) && cas.WhiteQueenSide {
			whiteQueenSide = false
		}

		if (file == 7 && rank == 4) && (cas.BlackQueenSide || cas.BlackKingSide) {

			blackKingSide = false
			blackQueenSide = false
		} else {
			if (file == 7 && rank == 7) && cas.BlackQueenSide {
				blackKingSide = false
			}
			if (file == 7 && rank == 0) && cas.BlackQueenSide {
				blackQueenSide = false
			}
		}

	}
	NewCastil := CastlingRights{
		WhiteQueenSide: whiteQueenSide,
		WhiteKingSide:  whiteKingSide,
		BlackKingSide:  blackKingSide,
		BlackQueenSide: blackQueenSide,
	}
	return NewCastil, nil
}

func MoveCounter(activeColor Colors, count int) int {
	if activeColor == White {
		return count + 1
	}
	return count
}

func FiftyMoveCounter(move Move, board [8][8]Piece, count int) int {
	if board[move.From.File][move.From.Rank].Type == Pawn {
		return 0
	}
	if board[move.To.File][move.To.Rank].Type != Empty {
		return 0
	}
	return count + 1
}

func MockFEN(NewBoard [8][8]Piece) Fen {
	fen := Fen{
		Board: NewBoard,
	}
	return fen
}
