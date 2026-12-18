package gametests

import (
	"testing"

	gameDTO "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	game "github.com/Mikhail-Tal63/Rooksy/internal/game/game_engine"
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_helpers"
	gamehelpers "github.com/Mikhail-Tal63/Rooksy/internal/game/game_helpers"
	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_validate"
)

func TestVerticalHorizontalPin(t *testing.T) {

	tests := []struct {
		name     string
		from     string
		to       string
		expected bool
	}{{
		name:     "Vertical rook pin from above - knight",
		from:     "4r2k/8/8/8/4N3/8/8/4K3 w - - 0 1",
		to:       "4r2k/8/8/2N5/8/8/8/4K3 w - - 0 1",
		expected: false,
	},
		{
			name:     "Vertical rook pin from below - bishop",
			from:     "3K4/8/8/3B4/8/8/8/3r3k w - - 0 1",
			to:       "3K4/8/8/8/4B3/8/8/3r3k w - - 0 1",
			expected: false,
		},
		{
			name:     "Vertical queen pin - pawn moves along pin",
			from:     "4q2k/8/8/8/8/8/4P3/4K3 w - - 0 1",
			to:       "4q2k/8/8/8/8/4P3/8/4K3 w - - 0 1",
			expected: true,
		},
		{
			name:     "Vertical queen pin from below - rook",
			from:     "2K5/8/8/2R5/8/8/8/2q4k w - - 0 1",
			to:       "2K5/8/8/5R2/8/8/8/2q4k w - - 0 1",
			expected: false,
		},
		{
			name:     "Vertical pin - black knight",
			from:     "4k3/8/8/4n3/8/8/8/K3R3 b - - 0 1",
			to:       "4k3/8/8/8/2n5/8/8/K3R3 b - - 0 1",
			expected: false,
		},
		{
			name:     "Vertical pin - black bishop by white queen",
			from:     "2k5/8/8/2b5/8/8/8/2Q4K b - - 0 1",
			to:       "2k5/8/8/8/3b4/8/8/2Q4K b - - 0 1",
			expected: false,
		},
		{
			name:     "Vertical pin on edge file",
			from:     "r6k/8/8/8/R7/8/8/K7 w - - 0 1",
			to:       "r6k/8/8/8/1R6/8/8/K7 w - - 0 1",
			expected: false,
		},
		{
			name:     "Vertical pin - rook captures pinning rook",
			from:     "4r2k/8/8/8/4R3/8/8/4K3 w - - 0 1",
			to:       "4R2k/8/8/8/8/8/8/4K3 w - - 0 1",
			expected: true,
		}, {
			name:     "Horizontal rook pin from left - knight",
			from:     "7k/8/8/8/r2N3K/8/8/8 w - - 0 1",
			to:       "7k/8/8/5N2/r6K/8/8/8 w - - 0 1",
			expected: false,
		},
		{
			name:     "Horizontal rook pin from right - bishop",
			from:     "7k/8/8/8/K2B3r/8/8/8 w - - 0 1",
			to:       "7k/8/8/4B3/K6r/8/8/8 w - - 0 1",
			expected: false,
		},
		{
			name:     "Horizontal queen pin from left",
			from:     "7k/8/8/8/q2R3K/8/8/8 w - - 0 1",
			to:       "7k/8/8/8/q3R2K/8/8/8 w - - 0 1",
			expected: true,
		},
		{
			name:     "Horizontal queen pin from right",
			from:     "7k/8/8/8/K2R3q/8/8/8 w - - 0 1",
			to:       "7k/8/8/3R4/K6q/8/8/8 w - - 0 1",
			expected: false,
		},
		{
			name:     "Horizontal pin - black knight",
			from:     "8/8/8/R2n3k/8/8/8/7K b - - 0 1",
			to:       "8/8/5n2/R6k/8/8/8/7K b - - 0 1",
			expected: false,
		},
		{
			name:     "Horizontal pin - black rook by white queen",
			from:     "8/8/8/k2r3Q/8/8/8/K7 b - - 0 1",
			to:       "8/8/8/k6Q/3r4/8/8/K7 b - - 0 1",
			expected: false,
		},
		{
			name:     "Horizontal pin - pawn",
			from:     "7k/8/8/8/r2P3K/8/8/8 w - - 0 1",
			to:       "7k/8/8/3P4/r6K/8/8/8 w - - 0 1",
			expected: false,
		},
		{
			name:     "Horizontal pin - rook captures pinning queen",
			from:     "7k/8/8/8/q2R3K/8/8/8 w - - 0 1",
			to:       "7k/8/8/8/R6K/8/8/8 w - - 0 1",
			expected: true,
		}, {
			name:     "No vertical pin - two friendly blockers",
			from:     "4r2k/8/8/4B3/4R3/8/8/4K3 w - - 0 1",
			to:       "4r2k/8/8/4B3/5R2/8/8/4K3 w - - 0 1",
			expected: true,
		},
		{
			name:     "No horizontal pin - two friendly blockers",
			from:     "7k/8/8/8/r1B1R2K/8/8/8 w - - 0 1",
			to:       "7k/8/8/4R3/r1B4K/8/8/8 w - - 0 1",
			expected: true,
		},
		{
			name:     "No vertical pin - attacker is bishop",
			from:     "4b2k/8/8/8/4R3/8/8/4K3 w - - 0 1",
			to:       "4b2k/8/8/8/5R2/8/8/4K3 w - - 0 1",
			expected: true,
		},
		{
			name:     "No horizontal pin - attacker is bishop",
			from:     "7k/8/8/8/b2R3K/8/8/8 w - - 0 1",
			to:       "7k/8/8/3R4/b6K/8/8/8 w - - 0 1",
			expected: true,
		},
	}

	for _, tc := range tests {
		pars1, err := ParseFEN(tc.from)
		if err != nil {
			panic(err)
		}

		pars2, err := ParseFEN(tc.to)
		if err != nil {
			panic(err)
		}

		moves, err := LocateMove(pars1, pars2)
		if err != nil {
			panic(err)
		}

		result, err := CheckPinedPeiceHorVir(pars1, *moves)
		if err != nil {
			panic(err)
		}

		if result != tc.expected {
			t.Errorf(
				"%s: expected %v, got %v",
				tc.name, tc.expected, result,
			)
		}
	}

}

func TestDiagnlePin(t *testing.T) {
	tests := []struct {
		name     string
		from     string
		to       string
		expected bool
	}{{
		name:     "Diagonal bishop pin NE",
		from:     "k6b/8/8/8/3R4/8/8/K7 w - - 0 1",
		to:       "k6b/8/8/8/4R3/8/8/K7 w - - 0 1",
		expected: false,
	},
		{
			name:     "Diagonal bishop pin NW",
			from:     "b6k/8/8/8/4R3/8/8/7K w - - 0 1",
			to:       "b6k/8/8/8/3R4/8/8/7K w - - 0 1",
			expected: false,
		},
		{
			name:     "Diagonal bishop pin SE",
			from:     "K6k/8/8/3R4/8/8/8/7b w - - 0 1",
			to:       "K6k/8/8/4R3/8/8/8/7b w - - 0 1",
			expected: false,
		},
		{
			name:     "Diagonal bishop pin SW",
			from:     "k6K/8/8/4R3/8/8/8/b7 w - - 0 1",
			to:       "k6K/8/8/3R4/8/8/8/b7 w - - 0 1",
			expected: false,
		},
		{
			name:     "Black diagonal bishop pin NE",
			from:     "K6B/8/8/8/3r4/8/8/k7 b - - 0 1",
			to:       "K6B/8/8/8/4r3/8/8/k7 b - - 0 1",
			expected: false,
		},
		{
			name:     "Black diagonal bishop pin NW",
			from:     "B6K/8/8/8/4r3/8/8/7k b - - 0 1",
			to:       "B6K/8/8/8/3r4/8/8/7k b - - 0 1",
			expected: false,
		},
		{
			name:     "Black diagonal queen pin SE",
			from:     "k6K/8/8/3r4/8/8/8/7Q b - - 0 1",
			to:       "k6K/8/8/4r3/8/8/8/7Q b - - 0 1",
			expected: false,
		},
		{
			name:     "Black diagonal queen pin SW",
			from:     "K6k/8/8/4r3/8/8/8/Q7 b - - 0 1",
			to:       "K6k/8/8/3r4/8/8/8/Q7 b - - 0 1",
			expected: false,
		},
		{
			name:     "No diagonal pin NE - two blockers",
			from:     "k6b/8/8/4N3/3R4/8/8/K7 w - - 0 1",
			to:       "k6b/8/8/4N3/4R3/8/8/K7 w - - 0 1",
			expected: true,
		},
		{
			name:     "No diagonal pin NW - two blockers",
			from:     "b6k/8/8/3N4/4R3/8/8/7K w - - 0 1",
			to:       "b6k/8/8/3N4/3R4/8/8/7K w - - 0 1",
			expected: true,
		},
		{
			name:     "No diagonal pin SE - two blockers",
			from:     "K6k/8/8/3R4/4N3/8/8/7b w - - 0 1",
			to:       "K6k/8/8/4R3/4N3/8/8/7b w - - 0 1",
			expected: true,
		},
		{
			name:     "No diagonal pin SW - two blockers",
			from:     "k6K/8/8/4R3/3N4/8/8/b7 w - - 0 1",
			to:       "k6K/8/8/3R4/3N4/8/8/b7 w - - 0 1",
			expected: true,
		},
		{
			name:     "No diagonal pin - attacker is rook",
			from:     "k6r/8/8/8/3R4/8/8/K7 w - - 0 1",
			to:       "k6r/8/8/8/4R3/8/8/K7 w - - 0 1",
			expected: true,
		},
		{
			name:     "No diagonal pin - friendly bishop",
			from:     "k6B/8/8/8/3R4/8/8/K7 w - - 0 1",
			to:       "k6B/8/8/8/4R3/8/8/K7 w - - 0 1",
			expected: true,
		},
		{
			name:     "No diagonal pin - piece outside pin line",
			from:     "k6b/8/8/4P3/4R3/8/8/K7 w - - 0 1",
			to:       "k6b/8/8/4P3/5R2/8/8/K7 w - - 0 1",
			expected: true,
		},
		{
			name:     "No diagonal pin - enemy blocker",
			from:     "k6b/8/8/4n3/3R4/8/8/K7 w - - 0 1",
			to:       "k6b/8/8/4n3/4R3/8/8/K7 w - - 0 1",
			expected: true,
		},
	}

	for _, test := range tests {
		parseFrom, err := ParseFEN(test.from)
		if err != nil {
			panic(err)
		}
		parseTo, err := ParseFEN(test.to)
		if err != nil {
			panic(err)
		}
		move, err := LocateMove(parseFrom, parseTo)
		if err != nil {
			panic(err)
		}
		pin, err := CheckPinedDiagnly(parseFrom, *move)
		if err != nil {
			panic(err)
		}
		if pin != test.expected {
			t.Errorf(
				"%s: expected %v, got %v",
				test.name, test.expected, pin,
			)
		}
	}
}
func TestProtectedPiece(t *testing.T) {
	tests := []struct {
		name     string
		fen      string
		square   string
		expected bool
	}{{
		name:     "Protected by rook vertically",
		fen:      "7k/8/8/8/3P4/8/8/K2R4 w - - 0 1",
		square:   "d4",
		expected: true,
	},
		{
			name:     "Protected by rook horizontally",
			fen:      "7k/8/8/8/R2P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by bishop",
			fen:      "7k/8/8/8/3P4/8/1B6/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by queen vertically",
			fen:      "7k/8/8/8/3P4/8/8/K2Q4 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by queen horizontally",
			fen:      "7k/8/8/8/Q2P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by queen diagonally",
			fen:      "7k/8/8/8/3P4/8/1Q6/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by knight",
			fen:      "7k/8/8/8/3P4/8/2N5/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by white pawn from left",
			fen:      "7k/8/8/8/3P4/2P5/8/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by white pawn from right",
			fen:      "7k/8/8/8/3P4/4P3/8/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by king",
			fen:      "7k/8/8/8/3P4/3K4/8/8 w - - 0 1",
			square:   "d4",
			expected: true,
		}, {
			name:     "Protected by rook from north",
			fen:      "7k/3R4/8/8/3P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by rook from east",
			fen:      "7k/8/8/8/3P2R1/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by bishop NE",
			fen:      "7k/8/5B2/8/3P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by bishop NW",
			fen:      "7k/8/1B6/8/3P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by bishop SE",
			fen:      "7k/8/8/8/3P4/8/5B2/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		}, {
			name:     "No defender",
			fen:      "7k/8/8/8/3P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Enemy rook is not a defender",
			fen:      "3r3k/8/8/8/3P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Rook wrong direction",
			fen:      "7k/8/8/8/3P4/2R5/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Bishop wrong direction",
			fen:      "7k/8/8/8/3P4/8/3B4/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Knight wrong offset",
			fen:      "7k/8/8/8/3P4/8/3N4/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Pawn directly behind target",
			fen:      "7k/8/8/8/3P4/3P4/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Pawn directly ahead of target",
			fen:      "7k/8/8/3P4/3P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "White pawn wrong direction",
			fen:      "7k/8/8/2P5/3P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "King outside protection range",
			fen:      "7k/8/8/8/3P4/8/3K4/8 w - - 0 1",
			square:   "d4",
			expected: false,
		}, {
			name:     "Rook blocked by friendly pawn",
			fen:      "7k/8/8/8/3P4/8/3P4/K2R4 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Rook blocked by enemy pawn",
			fen:      "7k/8/8/8/3P4/8/3p4/K2R4 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Bishop blocked by friendly rook",
			fen:      "7k/8/8/8/3P4/2R5/1B6/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Bishop blocked by enemy pawn",
			fen:      "7k/8/8/8/3P4/2p5/1B6/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Queen blocked by enemy knight",
			fen:      "7k/3Q4/3n4/8/3P4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Bishop blocked but blocking pawn protects",
			fen:      "7k/8/8/8/3P4/2P5/1B6/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Knight protects despite surrounding pieces",
			fen:      "7k/8/8/8/3P4/2pp4/2N5/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		}, {
			name:     "Protected by rook knight and pawn",
			fen:      "7k/8/8/8/3P4/4P3/2N5/K2R4 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Rook blocked but knight protects",
			fen:      "7k/8/8/8/3P4/8/2Np4/K2R4 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Piece attacked and protected simultaneously",
			fen:      "3r3k/8/8/8/3P4/4K3/8/8 w - - 0 1",
			square:   "d4",
			expected: true,
		}, {
			name:     "Protected by black pawn from left",
			fen:      "7k/8/8/2p5/3p4/8/8/K7 b - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by black pawn from right",
			fen:      "7k/8/8/4p3/3p4/8/8/K7 b - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Black pawn wrong direction",
			fen:      "7k/8/8/8/3p4/2p5/8/K7 b - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Protected by black rook",
			fen:      "3r3k/8/8/8/3p4/8/8/K7 b - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by black bishop",
			fen:      "7k/8/5b2/8/3p4/8/8/K7 b - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by black knight",
			fen:      "7k/8/8/5n2/3p4/8/8/K7 b - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by black queen",
			fen:      "7k/8/8/8/q2p4/8/8/K7 b - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Protected by black king",
			fen:      "8/8/8/4k3/3p4/8/8/K7 b - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "White attacker is not black defender",
			fen:      "8/3R3k/8/8/3p4/8/8/K7 b - - 0 1",
			square:   "d4",
			expected: false,
		}, {
			name:     "Protection independent of side to move",
			fen:      "7k/8/8/8/3P4/8/2N5/K7 b - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "Rook cannot protect itself",
			fen:      "7k/8/8/8/3R4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Queen cannot protect itself",
			fen:      "7k/8/8/8/3Q4/8/8/K7 w - - 0 1",
			square:   "d4",
			expected: false,
		},
		{
			name:     "Protected knight on corner",
			fen:      "N6k/8/8/8/8/8/8/R6K w - - 0 1",
			square:   "a8",
			expected: true,
		},
		{
			name:     "Protected bishop by another bishop",
			fen:      "7k/8/8/8/3B4/8/1B6/K7 w - - 0 1",
			square:   "d4",
			expected: true,
		},
		{
			name:     "No protection through board wrap",
			fen:      "7k/8/8/P7/7R/8/8/K7 w - - 0 1",
			square:   "a5",
			expected: false,
		}}
	for _, test := range tests {

		parseFrom, err := ParseFEN(test.fen)
		if err != nil {
			panic(err)
		}
		to, err := ParseEnPassant(test.square)
		color := parseFrom.Board[to.File][to.Rank].Color
		enamycolor := color
		if color == gameDTO.White {
			enamycolor++
		} else {
			enamycolor--
		}
		//fmt.Print(to)

		ownking, err := GetKingPosition(parseFrom, color)
		if err != nil {
			panic(err)
		}
		pin, err := CheckIfPieceIsSupported(parseFrom.Board, *to, *ownking, color)
		if err != nil {
			panic(err)
		}
		if pin != test.expected {
			t.Errorf(
				"%s: expected %v, got %v",
				test.name, test.expected, pin,
			)
		}
	}
}

func TestUpDateCastilingState(t *testing.T) {
	tests := []struct {
		name     string
		from     string
		to       string
		expected gameDTO.CastlingRights
	}{
		{
			name: "Normal knight move",
			from: "r3k2r/8/8/8/8/8/8/RN2K2R w KQkq - 0 1",
			to:   "r3k2r/8/8/8/8/2N5/8/R3K2R b KQkq - 1 1",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				WhiteQueenSide: true,
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "White king moves",
			from: "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			to:   "r3k2r/8/8/8/8/8/4K3/R6R b KQkq - 1 1",
			expected: gameDTO.CastlingRights{
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "Black king moves",
			from: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			to:   "r6r/4k3/8/8/8/8/8/R3K2R w KQkq - 1 2",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				WhiteQueenSide: true,
			},
		},
		{
			name: "White kingside rook moves",
			from: "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			to:   "r3k2r/8/8/8/8/8/7R/R3K3 b KQkq - 1 1",
			expected: gameDTO.CastlingRights{
				WhiteQueenSide: true,
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "White queenside rook moves",
			from: "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			to:   "r3k2r/8/8/8/8/8/R7/4K2R b KQkq - 1 1",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "Black kingside rook moves",
			from: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			to:   "r3k3/7r/8/8/8/8/8/R3K2R w KQkq - 1 2",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				WhiteQueenSide: true,
				BlackQueenSide: true,
			},
		},
		{
			name: "Black queenside rook moves",
			from: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			to:   "4k2r/r7/8/8/8/8/8/R3K2R w KQkq - 1 2",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				WhiteQueenSide: true,
				BlackKingSide:  true,
			},
		},
		{
			name: "White castles kingside",
			from: "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			to:   "r3k2r/8/8/8/8/8/8/R4RK1 b KQkq - 1 1",
			expected: gameDTO.CastlingRights{
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "White castles queenside",
			from: "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			to:   "r3k2r/8/8/8/8/8/8/2KR3R b KQkq - 1 1",
			expected: gameDTO.CastlingRights{
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "Black castles kingside",
			from: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			to:   "r4rk1/8/8/8/8/8/8/R3K2R w KQkq - 1 2",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				WhiteQueenSide: true,
			},
		},
		{
			name: "Black castles queenside",
			from: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			to:   "2kr3r/8/8/8/8/8/8/R3K2R w KQkq - 1 2",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				WhiteQueenSide: true,
			},
		},
		{
			name: "White rook captures black queenside rook",
			from: "r3k2r/8/8/8/8/8/8/R3K2R w KQkq - 0 1",
			to:   "R3k2r/8/8/8/8/8/8/4K2R b KQkq - 0 1",
			expected: gameDTO.CastlingRights{
				WhiteKingSide: true,
				BlackKingSide: true,
			},
		},
		{
			name: "Black rook captures white kingside rook",
			from: "r3k2r/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			to:   "r3k3/8/8/8/8/8/8/R3K2r w KQkq - 0 2",
			expected: gameDTO.CastlingRights{
				WhiteQueenSide: true,
				BlackQueenSide: true,
			},
		},
		{
			name: "White bishop captures black kingside rook",
			from: "r3k2r/6B1/8/8/8/8/8/R3K2R w KQkq - 0 1",
			to:   "r3k2B/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				WhiteQueenSide: true,
				BlackQueenSide: true,
			},
		},
		{
			name: "Black bishop captures white queenside rook",
			from: "r3k2r/8/8/8/8/8/1b6/R3K2R b KQkq - 0 1",
			to:   "r3k2r/8/8/8/8/8/8/b3K2R w KQkq - 0 2",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "White pawn promotes and captures rook",
			from: "r3k2r/6P1/8/8/8/8/8/R3K2R w KQkq - 0 1",
			to:   "r3k2Q/8/8/8/8/8/8/R3K2R b KQkq - 0 1",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				WhiteQueenSide: true,
				BlackQueenSide: true,
			},
		},
		{
			name: "Rook returns to original square",
			from: "r3k2r/8/8/8/8/8/7R/R3K3 w Qkq - 0 1",
			to:   "r3k2r/8/8/8/8/8/8/R3K2R b Qkq - 1 1",
			expected: gameDTO.CastlingRights{
				WhiteQueenSide: true,
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "King returns to original square",
			from: "r3k2r/8/8/8/8/8/4K3/R6R w kq - 0 1",
			to:   "r3k2r/8/8/8/8/8/8/R3K2R b kq - 1 1",
			expected: gameDTO.CastlingRights{
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name: "Rook moves from non-original square",
			from: "r3k2r/8/8/8/8/8/R7/4K2R w Kkq - 0 1",
			to:   "r3k2r/8/8/8/8/R7/8/4K2R b Kkq - 1 1",
			expected: gameDTO.CastlingRights{
				WhiteKingSide:  true,
				BlackKingSide:  true,
				BlackQueenSide: true,
			},
		},
		{
			name:     "Last castling right removed",
			from:     "r3k2r/8/8/8/8/8/8/R3K2R w K - 0 1",
			to:       "r3k2r/8/8/8/8/8/7R/R3K3 b K - 1 1",
			expected: gameDTO.CastlingRights{},
		},
		{
			name:     "No castling rights remaining",
			from:     "r3k2r/8/8/8/8/8/8/R3K2R w - - 0 1",
			to:       "r3k2r/8/8/8/8/8/4K3/R6R b - - 1 1",
			expected: gameDTO.CastlingRights{},
		},
	}

	for _, test := range tests {
		parseFrom, err := ParseFEN(test.from)
		if err != nil {
			panic(err)
		}
		parseTo, err := ParseFEN(test.to)
		if err != nil {
			panic(err)
		}
		move, err := LocateMove(parseFrom, parseTo)
		if err != nil {
			panic(err)
		}
		castileString, err := gamehelpers.CheckIfMoveIsCastil(*parseFrom, *parseTo)
		if err != nil {
			panic(err)
		}
		res, err := game.UpDateCastilingState(castileString, move, *parseFrom)
		if err != nil {
			panic(err)
		}

		if res != test.expected {
			t.Errorf(
				"%s: expected %v, got %v",
				test.name, test.expected, res,
			)
		}
	}
}

func TestDetectEnPassant(t *testing.T) {
	tests := []struct {
		name     string
		from     string
		to       string
		expected string
	}{
		{
			name:     "White double push with enemy pawn on left",
			from:     "4k3/8/8/8/3p4/8/4P3/4K3 w - - 0 1",
			to:       "4k3/8/8/8/3pP3/8/8/4K3 b - - 0 1",
			expected: "e3",
		},
		{
			name:     "White double push with enemy pawn on right",
			from:     "4k3/8/8/8/5p2/8/4P3/4K3 w - - 0 1",
			to:       "4k3/8/8/8/4Pp2/8/8/4K3 b - - 0 1",
			expected: "e3",
		},
		{
			name:     "Black double push with enemy pawn on left",
			from:     "4k3/3p4/8/2P5/8/8/8/4K3 b - - 0 1",
			to:       "4k3/8/8/2Pp4/8/8/8/4K3 w - - 0 2",
			expected: "d6",
		},
		{
			name:     "Black double push with enemy pawn on right",
			from:     "4k3/3p4/8/4P3/8/8/8/4K3 b - - 0 1",
			to:       "4k3/8/8/3pP3/8/8/8/4K3 w - - 0 2",
			expected: "d6",
		},
		{
			name:     "White double push with enemy pawns on both sides",
			from:     "4k3/8/8/8/3p1p2/8/4P3/4K3 w - - 0 1",
			to:       "4k3/8/8/8/3pPp2/8/8/4K3 b - - 0 1",
			expected: "e3",
		},
		{
			name:     "Black double push with enemy pawns on both sides",
			from:     "4k3/3p4/8/2P1P3/8/8/8/4K3 b - - 0 1",
			to:       "4k3/8/8/2PpP3/8/8/8/4K3 w - - 0 2",
			expected: "d6",
		},
		{
			name:     "White a-file double push",
			from:     "4k3/8/8/8/1p6/8/P7/4K3 w - - 0 1",
			to:       "4k3/8/8/8/Pp6/8/8/4K3 b - - 0 1",
			expected: "a3",
		},
		{
			name:     "White h-file double push",
			from:     "4k3/8/8/8/6p1/8/7P/4K3 w - - 0 1",
			to:       "4k3/8/8/8/6pP/8/8/4K3 b - - 0 1",
			expected: "h3",
		},
		{
			name:     "Black a-file double push",
			from:     "4k3/p7/8/1P6/8/8/8/4K3 b - - 0 1",
			to:       "4k3/8/8/pP6/8/8/8/4K3 w - - 0 2",
			expected: "a6",
		},
		{
			name:     "Black h-file double push",
			from:     "4k3/7p/8/6P1/8/8/8/4K3 b - - 0 1",
			to:       "4k3/8/8/6Pp/8/8/8/4K3 w - - 0 2",
			expected: "h6",
		},
		{
			name:     "White double push without adjacent pawn",
			from:     "4k3/8/8/8/8/8/4P3/4K3 w - - 0 1",
			to:       "4k3/8/8/8/4P3/8/8/4K3 b - - 0 1",
			expected: "-",
		},
		{
			name:     "Black double push without adjacent pawn",
			from:     "4k3/4p3/8/8/8/8/8/4K3 b - - 0 1",
			to:       "4k3/8/8/4p3/8/8/8/4K3 w - - 0 2",
			expected: "-",
		},
		{
			name:     "Adjacent pawn has same color",
			from:     "4k3/8/8/8/3P4/8/4P3/4K3 w - - 0 1",
			to:       "4k3/8/8/8/3PP3/8/8/4K3 b - - 0 1",
			expected: "-",
		},
		{
			name:     "Adjacent enemy piece is not a pawn",
			from:     "4k3/8/8/8/3n4/8/4P3/4K3 w - - 0 1",
			to:       "4k3/8/8/8/3nP3/8/8/4K3 b - - 0 1",
			expected: "-",
		},
		{
			name:     "White single pawn push",
			from:     "4k3/8/8/8/3p4/4P3/8/4K3 w - - 0 1",
			to:       "4k3/8/8/8/3pP3/8/8/4K3 b - - 0 1",
			expected: "-",
		},
		{
			name:     "Black single pawn push",
			from:     "4k3/8/3p4/4P3/8/8/8/4K3 b - - 0 1",
			to:       "4k3/8/8/3pP3/8/8/8/4K3 w - - 0 2",
			expected: "-",
		},
		{
			name:     "Normal pawn capture",
			from:     "4k3/8/8/8/3p4/4P3/8/4K3 w - - 0 1",
			to:       "4k3/8/8/8/3P4/8/8/4K3 b - - 0 1",
			expected: "-",
		},
		{
			name:     "Rook moves two squares",
			from:     "4k3/8/8/8/8/1p6/8/R3K3 w - - 0 1",
			to:       "4k3/8/8/8/8/Rp6/8/4K3 b - - 1 1",
			expected: "-",
		},
		{
			name:     "Previous en passant opportunity expires",
			from:     "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 2",
			to:       "4k3/8/8/3pP3/8/8/8/5K2 b - - 1 2",
			expected: "-",
		},
		{
			name:     "En passant capture does not create new target",
			from:     "4k3/8/8/3pP3/8/8/8/4K3 w - d6 0 2",
			to:       "4k3/8/3P4/8/8/8/8/4K3 b - - 0 2",
			expected: "-",
		},
	}

	for _, test := range tests {
		parseFrom, err := ParseFEN(test.from)
		if err != nil {
			panic(err)
		}
		parseTo, err := ParseFEN(test.to)
		if err != nil {
			panic(err)
		}
		move, err := LocateMove(parseFrom, parseTo)
		if err != nil {
			panic(err)
		}
		res, err := game.DetectEnPassant(*parseFrom, *move)
		if err != nil {
			panic(err)
		}

		if res != test.expected {
			t.Errorf(
				"%s: expected %v, got %v",
				test.name, test.expected, res,
			)
		}
	}
}
