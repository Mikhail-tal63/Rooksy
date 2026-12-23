package gamevalidate

import (
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_errors"
	gamehelpers "github.com/Mikhail-Tal63/Rooksy/internal/game/game_helpers"
)

func ValidateBishopMove(fen, secondFEN *Fen) (bool, error) {
	move, err := gamehelpers.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	notPined, err := CheckPinedPeice(fen, *move)
	if err != nil {
		return false, err
	}
	if !notPined {
		return false, ErrIllegalMove
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := gamehelpers.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}
	isItCheck, err := AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, ErrKingInCheck
	}
	if isItCheck {
		stillInCheck, err := AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, ErrKingInCheck
		}
	}
	legalMove, err := ValidateDiagnalMoves(*move, *fen)
	if err != nil {
		return false, err
	}
	if !legalMove {
		return false, ErrIllegalMove
	}
	return true, nil
}
func ValidateKnightMove(fen, secondFEN *Fen) (bool, error) {
	move, err := gamehelpers.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	pin, err := CheckPinedPeice(fen, *move)
	if err != nil {
		return false, nil
	}
	if !pin {
		return false, ErrIllegalMove
	}
	legal, err := ValidateLShapedMoves(*move, *fen)
	if err != nil {
		return false, err
	}
	if !legal {
		return false, ErrIllegalMove
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := gamehelpers.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}
	isItCheck, err := AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if isItCheck {
		stillInCheck, err := AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, ErrKingInCheck
		}
	}
	return true, nil
}
func ValidateQueenMove(fen, secondFEN *Fen) (bool, error) {
	move, err := gamehelpers.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}

	notPined, err := CheckPinedPeice(fen, *move)
	if err != nil {
		return false, err
	}
	if !notPined {
		return false, ErrIllegalMove
	}
	var legalMove bool

	if move.From.File == move.To.File || move.From.Rank == move.To.Rank {
		legalMove, err = ValidateVirHorzMoves(*move, *fen)
		if err != nil {
			return false, err
		}
	} else {
		legalMove, err = ValidateDiagnalMoves(*move, *fen)
		if err != nil {
			return false, err
		}
	}

	if !legalMove {
		return false, ErrIllegalMove
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := gamehelpers.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}

	isItCheck, err := AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if isItCheck {
		stillInCheck, err := AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, ErrKingInCheck
		}
	}
	return true, nil
}
func ValidateRookMove(fen, secondFEN *Fen) (bool, error) {
	move, err := gamehelpers.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	notPined, err := CheckPinedPeice(fen, *move)
	if err != nil {
		return false, err
	}
	if !notPined {
		return false, ErrIllegalMove
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := gamehelpers.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}
	isItCheck, err := AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if isItCheck {
		stillInCheck, err := AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, ErrKingInCheck
		}
	}
	legalMove, err := ValidateVirHorzMoves(*move, *fen)
	if err != nil {
		return false, err
	}
	if !legalMove {
		return false, ErrIllegalMove
	}
	return true, nil
}
func ValidatePawnMove(fen, secondFEN *Fen) (bool, error) {
	move, err := gamehelpers.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	pin, err := CheckPinedPeice(fen, *move)
	if err != nil {
		return false, err
	}
	if !pin {
		return false, ErrIllegalMove
	}

	legal, err := ValidateLegalPawnMoves(*move, *fen)
	if err != nil {
		return false, err
	}
	if !legal {
		return false, ErrIllegalMove
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := gamehelpers.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}
	isItCheck, err := AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	didYouCapturPinedEnpassent, err := AreYouInCheck(secondFEN.Board, *ownking)
	if err != nil {
		return false, err
	}
	if didYouCapturPinedEnpassent {
		return false, ErrIllegalMove
	}
	if isItCheck {
		stillInCheck, err := AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, ErrKingInCheck
		}
	}
	return true, nil
}
func ValidateKingMove(fen, secondFEN *Fen) (bool, error) {

	move, err := gamehelpers.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	enamycolor := color
	if color == White {
		enamycolor++
	} else {
		enamycolor--
	}
	king, err := gamehelpers.GetKingPosition(fen, enamycolor)
	if err != nil {
		return false, err
	}
	ownking, err := gamehelpers.GetKingPosition(fen, fen.Board[move.From.File][move.From.Rank].Color)
	if err != nil {
		return false, err
	}
	legal, err := ValidateLegalKingMoves(*move, fen.Board, *king, *ownking)
	if err != nil {
		return false, err
	}
	if !legal {
		return false, ErrIllegalMove
	}

	valid, err := ValidateKingSquare(*move, *fen, *king, color)
	if err != nil {
		return false, err
	}
	if !valid {
		return false, ErrIllegalMove
	}
	return true, nil
}
func ValidateCastiling(fen Fen, castil string) (bool, error) {
	var color Colors = 0
	if castil == "K" || castil == "Q" {
		color = 1
	}
	king, err := gamehelpers.GetKingPosition(&fen, color)
	if err != nil {
		return false, err
	}

	ownking, err := gamehelpers.GetKingPosition(&fen, color^1)
	if err != nil {
		return false, err
	}

	isItCheck, err := AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, ErrKingInCheck
	}
	if isItCheck {
		return false, nil
	}

	legal, err := ValidateLegalCastiling(fen.Board, *king, castil, fen.Castling)
	if err != nil {
		return false, err
	}
	if !legal {
		return false, ErrInvalidCastling
	}
	return true, nil
}
