package game

import (
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_errors"
	h "github.com/Mikhail-Tal63/Rooksy/internal/game/game_helpers"
)

func ValidateBishopMove(fen, secondFEN *Fen) (bool, error) {
	move, err := h.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	notPined, err := h.CheckPinedPeice(fen, *move)
	if err != nil {
		return false, err
	}
	if !notPined {
		return false, ErrIllegalMove
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := h.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}
	isItCheck, err := h.AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if isItCheck {
		stillInCheck, err := h.AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, nil
		}
	}
	legalMove, err := h.ValidateDiagnalMoves(*move, *fen)
	if err != nil {
		return false, err
	}
	if !legalMove {
		return false, nil
	}
	return true, nil
}
func ValidateKnightMove(fen, secondFEN *Fen) (bool, error) {
	move, err := h.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	pin, err := h.CheckPinedPeice(fen, *move)
	if err != nil {
		return false, nil
	}
	if !pin {
		return false, err
	}
	legal, err := h.ValidateLShapedMoves(*move, *fen)
	if err != nil {
		return false, err
	}
	if !legal {
		return false, nil
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := h.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}
	isItCheck, err := h.AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if isItCheck {
		stillInCheck, err := h.AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, nil
		}
	}
	return true, nil
}
func ValidateQueenMove(fen, secondFEN *Fen) (bool, error) {
	move, err := h.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}

	notPined, err := h.CheckPinedPeice(fen, *move)
	if err != nil {
		return false, err
	}
	if !notPined {
		return false, nil
	}
	var legalMove bool

	if move.From.File == move.To.File || move.From.Rank == move.To.Rank {
		legalMove, err = h.ValidateVirHorzMoves(*move, *fen)
		if err != nil {
			return false, err
		}
	} else {
		legalMove, err = h.ValidateDiagnalMoves(*move, *fen)
		if err != nil {
			return false, err
		}
	}

	if !legalMove {
		return false, nil
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := h.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}

	isItCheck, err := h.AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if isItCheck {
		stillInCheck, err := h.AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, nil
		}
	}
	return true, nil
}
func ValidateRookMove(fen, secondFEN *Fen) (bool, error) {
	move, err := h.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	notPined, err := h.CheckPinedPeice(fen, *move)
	if err != nil {
		return false, err
	}
	if !notPined {
		return false, ErrIllegalMove
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := h.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}
	isItCheck, err := h.AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if isItCheck {
		stillInCheck, err := h.AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, nil
		}
	}
	legalMove, err := h.ValidateVirHorzMoves(*move, *fen)
	if err != nil {
		return false, err
	}
	if !legalMove {
		return false, ErrIllegalMove
	}
	return true, nil
}
func ValidatePawnMove(fen, secondFEN *Fen) (bool, error) {
	move, err := h.LocateMove(fen, secondFEN)
	if err != nil {
		return false, err
	}
	pin, err := h.CheckPinedPeice(fen, *move)
	if err != nil {
		return false, nil
	}
	if !pin {
		return false, nil
	}

	legal, err := h.ValidateLegalPawnMoves(*move, *fen)
	if err != nil {
		return false, err
	}
	if !legal {
		return false, nil
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	ownking, err := h.GetKingPosition(fen, color)
	if err != nil {
		return false, err
	}
	isItCheck, err := h.AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	didYouCapturPinedEnpassent, err := h.AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if didYouCapturPinedEnpassent {
		return false, nil
	}
	if isItCheck {
		stillInCheck, err := h.AreYouInCheck(secondFEN.Board, *ownking)
		if err != nil {
			return false, err
		}
		if stillInCheck {
			return false, nil
		}
	}
	return true, nil
}
func ValidateKingMove(fen, secondFEN *Fen) (bool, error) {

	move, err := h.LocateMove(fen, secondFEN)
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
	king, err := h.GetKingPosition(fen, enamycolor)
	if err != nil {
		return false, nil
	}
	ownking, err := h.GetKingPosition(fen, fen.Board[move.From.File][move.From.Rank].Color)
	if err != nil {
		return false, nil
	}
	legal, err := h.ValidateLegalKingMoves(*move, fen.Board, *king, *ownking)
	if err != nil {
		return false, nil
	}
	if !legal {
		return false, nil
	}

	valid, err := h.ValidateKingSquare(*move, *fen, *king, color)
	if err != nil {
		return false, err
	}
	if !valid {
		return false, nil
	}
	return true, nil
}
func ValidateCastiling(fen Fen, castil string) (bool, error) {
	var color Colors = 0
	if castil == "K" || castil == "Q" {
		color = 1
	}

	king, err := h.GetKingPosition(&fen, color)
	if err != nil {
		return false, err
	}
	ownking, err := h.GetKingPosition(&fen, color^1)
	if err != nil {
		return false, err
	}
	isItCheck, err := h.AreYouInCheck(fen.Board, *ownking)
	if err != nil {
		return false, err
	}
	if isItCheck {
		return false, nil
	}
	legal, err := h.ValidateLegalCastiling(fen.Board, *king, castil, fen.Castling)
	if err != nil {
		return false, err
	}
	if !legal {
		return false, nil
	}
	return true, nil
}
