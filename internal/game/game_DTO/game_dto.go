package gameDTO

import (
	"github.com/google/uuid"
)

type Fen struct {
	Board [8][8]Piece

	ActiveColor   Colors
	Castling      CastlingRights
	EnPassant     string
	FiftyMove     int
	FullmoveCount int
}

type Colors int

const (
	White Colors = iota
	Black
)

type Square int

const (
	Empty Square = iota
	Pawn
	Knight
	Bishop
	Rook
	Queen
	King
)

type Piece struct {
	Type  Square
	Color Colors
}

type CastlingRights struct {
	WhiteKingSide  bool
	WhiteQueenSide bool
	BlackKingSide  bool
	BlackQueenSide bool
}

type RookMoves struct {
	File int
	Rank int
}

type Position struct {
	File int
	Rank int
}

type Move struct {
	From Position
	To   Position
}

type CsreateGamePayload struct {
}

type Game struct {
}

type CreateGameByLinkPayload struct {
	TimeControlMs int64 `json:"time_control"`
	WhiteTimeMs   int64 `json:"white_time"`
	BlackTimeMs   int64 `json:"black_time"`
}
type JoinGameByLinkPayload struct {
	BlackID uuid.UUID
	ID      uuid.UUID
}
type MakeMovePayload struct {
	Board [8][8]Piece
	Id    uuid.UUID
}
