package game

import (
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	gamehelpers "github.com/Mikhail-Tal63/Rooksy/internal/game/game_helpers"
)

func SubmitMove(stringfen string, NewBoard [8][8]Piece) (*Fen, *Move, error) {
	fen, err := gamehelpers.ParseFEN(stringfen)
	if err != nil {
		return nil, nil, err
	}

	newfen := MockFEN(NewBoard)
	move, err := gamehelpers.LocateMove(fen, &newfen)
	if err != nil {
		return nil, nil, err
	}
	castileString, err := gamehelpers.CheckIfMoveIsCastil(*fen, newfen)
	if err != nil {
		return nil, nil, err
	}
	legal, err := ValidateMove(castileString, move, *fen, newfen)
	if err != nil {
		return nil, nil, err
	}
	if !legal {
		return nil, nil, err
	}

	enPassant, err := DetectEnPassant(*fen, *move)
	if err != nil {
		return nil, nil, err
	}
	castil, err := UpDateCastilingState(castileString, move, *fen)
	if err != nil {
		return nil, nil, err
	}
	moveCount := MoveCounter(fen.ActiveColor, fen.FullmoveCount)
	fiftymove := FiftyMoveCounter(*move, fen.Board, fen.FiftyMove)
	finalFEN := Fen{
		Board:         NewBoard,
		ActiveColor:   fen.ActiveColor ^ 1,
		EnPassant:     enPassant,
		Castling:      castil,
		FiftyMove:     fiftymove,
		FullmoveCount: moveCount,
	}
	return &finalFEN, move, nil
}
