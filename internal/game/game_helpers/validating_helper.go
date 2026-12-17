package gamehelpers

import (
	"fmt"
	"math"

	. "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	"github.com/Mikhail-Tal63/Rooksy/internal/game/game_errors"
)

/*
P_somthing is refrence for pined peice
P2 P3 refrence to the level of each function
*/

// returns the move the have been made
func LocateMove(firstFEN, secondFEN *Fen) (*Move, error) {

	var from, to Position
	for i := 0; i < 8; i++ {
		for j := 0; j < 8; j++ {
			if firstFEN.Board[i][j] != secondFEN.Board[i][j] {
				if secondFEN.Board[i][j].Type == Empty {
					from = Position{
						File: i,
						Rank: j,
					}
				} else {
					to = Position{
						File: i,
						Rank: j,
					}
				}
			}
		}
	}

	move := &Move{
		From: from,
		To:   to,
	}
	return move, nil
}

// checks if piece can go to certin squire
func ValidateVirHorzMoves(move Move, fen Fen) (bool, error) {
	var from, to Position = move.From, move.To
	board := fen.Board
	if from == to {

		return false, nil
	}

	if from.File == to.File {

		if from.Rank > to.Rank {
			for i := to.Rank + 1; i < from.Rank; i++ {
				if board[from.File][i].Type != Empty {

					return false, nil
				}
			}
		} else {
			for i := from.Rank + 1; i < to.Rank; i++ {
				if board[from.File][i].Type != Empty {

					return false, nil
				}
			}
		}

	} else if from.Rank == to.Rank {

		if from.File > to.File {
			for i := to.File + 1; i < from.File; i++ {
				if board[from.File][i].Type != Empty {

					return false, nil
				}
			}
		} else {
			for i := from.File + 1; i < to.File; i++ {
				if board[i][from.Rank].Type != Empty {

					return false, nil
				}
			}
		}

	} else {

		return false, nil
	}
	return true, nil

}
func ValidateDiagnalMoves(move Move, fen Fen) (bool, error) {
	var from, to Position = move.From, move.To
	board := fen.Board
	if from.File < to.File && from.Rank < to.Rank {
		if to.File-from.File != to.Rank-from.Rank {
			return false, nil
		}
		l := from.File + 1
		r := from.Rank + 1

		for l < to.File && r < to.Rank {
			if board[l][r].Type != Empty {
				return false, nil
			}
			l++
			r++
		}
	} else if from.File > to.File && from.Rank > to.Rank {
		if to.File-from.File != to.Rank-from.Rank {
			return false, nil
		}
		l := from.File - 1
		r := from.Rank - 1
		for l > to.File && r > to.Rank {
			if board[l][r].Type != Empty {
				return false, nil
			}
			l--
			r--
		}
	} else if from.File < to.File && from.Rank > to.Rank {

		if math.Abs(float64(from.File)-float64(to.File)) != math.Abs(float64(from.Rank)-float64(to.Rank)) {
			return false, nil
		}

		l := from.File + 1
		r := from.Rank - 1
		for l < to.File && r > to.Rank {
			if board[l][r].Type != Empty {
				return false, nil
			}
			l++
			r--
		}
	} else if from.File > to.File && from.Rank < to.Rank {
		if math.Abs(float64(from.File)-float64(to.File)) != math.Abs(float64(from.Rank)-float64(to.Rank)) {
			return false, nil
		}
		l := from.File - 1
		r := from.Rank + 1
		for l > to.File && r < to.Rank {
			if board[l][r].Type != Empty {
				return false, nil
			}
			l--
			r++
		}
	}
	return true, nil
}
func ValidateLShapedMoves(move Move, fen Fen) (bool, error) {
	if move.To.File > 7 || move.To.Rank < 0 {
		return false, nil
	}
	if move.From.File > 7 || move.From.Rank < 0 {
		return false, nil
	}
	color := fen.Board[move.From.File][move.From.Rank].Color
	board := fen.Board
	from := move.From
	rank := move.To.Rank
	file := move.To.File
	if board[file][rank].Color == color && board[file][rank].Type != Empty {
		return false, nil
	}
	switch {
	case rank == from.Rank+1 && file == from.File+2:
		return true, nil
	case rank == from.Rank-1 && file == from.File+2:
		return true, nil
	case rank == from.Rank-2 && file == from.File+1:
		return true, nil
	case rank == from.Rank-2 && file == from.File-1:
		return true, nil
	case rank == from.Rank-1 && file == from.File-2:
		return true, nil
	case rank == from.Rank+1 && file == from.File-2:
		return true, nil
	case rank == from.Rank+2 && file == from.File-1:
		return true, nil
	case rank == from.Rank+2 && file == from.File+1:
		return true, nil
	default:
		return false, nil
	}

}
func ValidateLegalPawnMoves(move Move, fen Fen) (bool, error) {
	if move.To.File > 7 || move.To.Rank < 0 {
		return false, nil
	}
	if move.From.File > 7 || move.From.Rank < 0 {
		return false, nil
	}

	color := fen.Board[move.From.File][move.From.Rank].Color
	board := fen.Board
	from := move.From
	file := move.To.File
	rank := move.To.Rank

	if fen.EnPassant != "" {
		enpassant, err := ParseEnPassant(fen.EnPassant)
		if err != nil {
			return false, err
		}

		if enpassant != nil && *enpassant == move.To {
			return true, nil
		}
	}
	if rank == from.Rank {
		if color == White {

			switch {
			case from.File+1 < 8 && file == from.File+1 && board[file][rank].Type == Empty:
				return true, nil
			case from.File+2 < 8 && file == from.File+2 &&
				board[file-1][rank].Type == Empty && board[file][rank].Type == Empty && from.File == 1:
				return true, nil
			default:
				return false, nil
			}
		} else {
			switch {
			case from.File-1 > 0 && file == from.File-1 && board[file][rank].Type == Empty:
				return true, nil
			case from.File-2 > 0 && file == from.File-2 &&
				board[file+1][rank].Type == Empty && board[file][rank].Type == Empty && from.File == 6:
				return true, nil
			default:
				return false, nil
			}
		}
	} else {
		if color == White {
			switch {
			case from.File+1 < 8 && from.Rank+1 < 8 &&
				rank == from.Rank+1 && file == from.File+1 &&
				board[file][rank].Type != Empty && board[file][rank].Color != color:
				return true, nil
			case from.File+1 < 8 && from.Rank-1 > 0 &&
				rank == from.Rank-1 && file == from.File+1 &&
				board[file][rank].Type != Empty && board[file][rank].Color != color:
				return true, nil
			default:
				return false, nil
			}
		} else {
			switch {
			case from.File-1 > 0 && from.Rank+1 < 8 &&
				rank == from.Rank+1 && file == from.File-1 &&
				board[file][rank].Type != Empty && board[file][rank].Color != color:
				return true, nil
			case from.File-1 > 0 && from.Rank-1 > 0 &&
				rank == from.Rank-1 && file == from.File-1 &&
				board[file][rank].Type != Empty && board[file][rank].Color != color:
				return true, nil
			default:
				return false, nil
			}
		}
	}

}
func ValidateLegalKingMoves(move Move, board [8][8]Piece, king, ownking Position) (bool, error) {
	from := move.From
	to := move.To
	if to.File > 7 || to.Rank < 0 {
		return false, nil
	}
	if from.File > 7 || from.Rank < 0 {
		return false, nil
	}
	if board[to.File][to.Rank].Type != Empty && board[to.File][to.Rank].Color == board[from.File][from.Rank].Color {
		return false, nil
	}
	f := math.Abs(float64(from.File) - float64(to.File))
	t := math.Abs(float64(from.Rank) - float64(to.Rank))
	if f > 1 || t > 1 || (t == 0 && f == 0) {
		return false, nil
	}

	if board[to.File][to.Rank].Type != Empty {
		isItProtected, err := CheckIfPieceIsSupported(board, to, king, board[ownking.File][ownking.Rank].Color)
		if err != nil {
			return false, nil
		}
		if isItProtected {
			return false, nil
		}
	}
	return true, nil
}

// checking pined piece
func CheckPinedPeice(fen *Fen, move Move) (bool, error) {

	hv, err := CheckPinedPeiceHorVir(fen, move)
	if err != nil {
		return false, err
	}
	if !hv {
		return false, nil
	}
	diagnlly, err := CheckPinedDiagnly(fen, move)
	if err != nil {
		return false, err
	}
	if !diagnlly {
		return false, nil
	}
	return true, nil
}
func CheckPinedPeiceHorVir(fen *Fen, move Move) (bool, error) {
	from := move.From
	to := move.To
	board := fen.Board
	color := fen.Board[from.File][from.Rank].Color
	king, err := GetKingPosition(fen, color)
	if err != nil {
		return false, fmt.Errorf("could not find king : validate_helper")
	}

	if from.File == king.File {

		ra, err := P2_CheckRank(board, from, color, *king, to)
		if err != nil {
			return false, err
		}
		if !ra {
			return false, nil
		}
	}
	if from.Rank == king.Rank {
		fi, err := P2_CheckFile(board, from, color, *king, to)
		if err != nil {
			return false, err
		}
		if !fi {
			return false, nil
		}
	}

	return true, nil
}
func CheckPinedDiagnly(fen *Fen, move Move) (bool, error) {
	from := move.From
	to := move.To
	board := fen.Board
	color := fen.Board[from.File][from.Rank].Color
	king, err := GetKingPosition(fen, color)

	if err != nil {

		return false, fmt.Errorf("could not find king : validate_helper")
	}

	if math.Abs(float64(king.File)-float64(from.File)) == math.Abs(float64(king.Rank)-float64(from.Rank)) {
		if from.File > king.File {
			return P2_CheckUpperDiagnal(board, from, color, *king, to)
		} else {
			return P2_CheckLowerDiagnal(board, from, color, *king, to)
		}
	}
	return true, nil
}

// level 2 pin check funcs

func P2_CheckRank(board [8][8]Piece, from Position, color Colors, king Position, to Position) (bool, error) {
	if from.File == king.File {
		if from.Rank > king.Rank {

			pass := false
			for i := king.Rank + 1; i < from.Rank; i++ {

				if board[king.File][i].Type != Empty {
					pass = true

					break
				}
			}
			if !pass {
				for i := from.Rank + 1; i < 8; i++ {

					if board[king.File][i].Type != Empty {
						if board[king.File][i].Type == Queen && board[king.File][i].Color != color {
							if king.File == to.File {
								return true, nil
							}
							return false, nil
						}
						if board[king.File][i].Type == Rook && board[king.File][i].Color != color {
							if king.File == to.File {
								return true, nil
							}
							return false, nil
						}
						break
					}
				}
			}

		} else {
			pass := false
			for i := king.Rank - 1; i > from.Rank; i-- {

				if board[king.File][i].Type != Empty {
					pass = true

					break
				}
			}
			if !pass {
				for i := from.Rank - 1; i >= 0; i-- {

					if board[king.File][i].Type != Empty {

						if board[king.File][i].Type == Queen && board[king.File][i].Color != color {
							if king.File == to.File {
								return true, nil
							}
							return false, nil
						}
						if board[king.File][i].Type == Rook && board[king.File][i].Color != color {
							if king.File == to.File {
								return true, nil
							}
							return false, nil
						}
						break
					}
				}
			}
		}

	}

	return true, nil
}
func P2_CheckFile(board [8][8]Piece, from Position, color Colors, king Position, to Position) (bool, error) {

	if from.File > king.File {

		pass := false
		for i := king.File + 1; i < from.File; i++ {

			if board[i][king.Rank].Type != Empty {
				pass = true

				break
			}
		}
		if !pass {
			for i := from.File + 1; i < 8; i++ {

				if board[i][king.Rank].Type != Empty {

					if board[i][king.Rank].Type == Queen && board[i][king.Rank].Color != color {
						if king.Rank == to.Rank {
							return true, nil
						}

						return false, nil
					}
					if board[i][king.Rank].Type == Rook && board[i][king.Rank].Color != color {
						if king.Rank == to.Rank {
							return true, nil
						}
						return false, nil
					}
					break
				}
			}
		}

	} else {
		pass := false
		for i := king.File - 1; i > from.File; i-- {

			if board[i][king.Rank].Type != Empty {
				pass = true
				break
			}
		}
		if !pass {
			for i := from.File - 1; i >= 0; i-- {

				if board[i][king.Rank].Type != Empty {
					if board[i][king.Rank].Type == Queen && board[i][king.Rank].Color != color {
						if king.Rank == to.Rank {
							return true, nil
						}
						return false, nil
					}
					if board[i][king.Rank].Type == Rook && board[i][king.Rank].Color != color {
						if king.Rank == to.Rank {
							return true, nil
						}
						return false, nil
					}
					break
				}
			}
		}
	}

	return true, nil
}

// diagnal checkers
func P2_CheckUpperDiagnal(board [8][8]Piece, from Position, color Colors, king Position, to Position) (bool, error) {
	if from.Rank > king.Rank {
		return P3_CheckUpperRightDiagnal(board, from, color, king, to)
	} else {
		return P3_CheckUpperLeftDiagnal(board, from, color, king, to)
	}

}
func P2_CheckLowerDiagnal(board [8][8]Piece, from Position, color Colors, king Position, to Position) (bool, error) {
	if from.Rank > king.Rank {
		return P3_CheckLowerRightDiagnal(board, from, color, king, to)
	} else {
		return P3_CheckLowerLeftDiagnal(board, from, color, king, to)

	}
}

// level 3 Pin check funcs
func P3_CheckUpperRightDiagnal(board [8][8]Piece, from Position, color Colors, king Position, to Position) (bool, error) {
	l := king.Rank + 1
	r := king.File + 1
	for l < from.Rank && r < from.File {

		if board[r][l].Type != Empty {

			return true, nil
		}
		r++
		l++
	}
	l = from.Rank + 1
	r = from.File + 1
	for l < 8 && r < 8 {
		if board[r][l].Type != Empty {

			if board[r][l].Type == Queen && board[r][l].Color != color {
				if to.File-to.Rank != from.File-from.Rank {
					return false, nil
				}
				return true, nil

			}
			if board[r][l].Type == Bishop && board[r][l].Color != color {
				if to.File-to.Rank != from.File-from.Rank {
					return false, nil
				}
				return true, nil

				//if you suptact from-from and to -to and got same answear you good else bad
			}
			return true, nil
		}
		r++
		l++
	}
	return true, nil
}
func P3_CheckUpperLeftDiagnal(board [8][8]Piece, from Position, color Colors, king Position, to Position) (bool, error) {
	l := king.Rank - 1
	r := king.File + 1
	for l > from.Rank && r < from.File {

		if board[r][l].Type != Empty {

			return true, nil
		}
		r++
		l--
	}
	l = from.Rank - 1
	r = from.File + 1
	for l >= 0 && r < 8 {
		if board[r][l].Type != Empty {

			if board[r][l].Type == Queen && board[r][l].Color != color {
				if math.Abs(float64(to.File)-float64(from.Rank)) != math.Abs(float64(to.Rank)-float64(from.File)) {
					return false, nil
				}
				return true, nil

			}
			if board[r][l].Type == Bishop && board[r][l].Color != color {
				if math.Abs(float64(to.File)-float64(from.Rank)) != math.Abs(float64(to.Rank)-float64(from.File)) {
					return false, nil
				}
				return true, nil

				//if you suptact from-from and to -to and got same answear you good else bad
			}
			return true, nil
		}
		r++
		l--
	}
	return true, nil
}
func P3_CheckLowerRightDiagnal(board [8][8]Piece, from Position, color Colors, king Position, to Position) (bool, error) {
	l := king.Rank + 1
	r := king.File - 1
	for l < from.Rank && r > from.File {

		if board[r][l].Type != Empty {

			return true, nil
		}
		r--
		l++
	}
	l = from.Rank + 1
	r = from.File - 1
	for l < 8 && r >= 0 {

		if board[r][l].Type != Empty {

			if board[r][l].Type == Queen && board[r][l].Color != color {
				if from.File-from.Rank == to.File-to.Rank {
					return false, nil
				}
				if from.File == to.File || to.Rank == from.Rank {
					return false, nil
				}
				return true, nil

			}
			if board[r][l].Type == Bishop && board[r][l].Color != color {
				if from.File-from.Rank == to.File-to.Rank {
					return false, nil
				}
				if from.File == to.File || to.Rank == from.Rank {
					return false, nil
				}
				return true, nil

				//if you suptact from-from and to -to and got same answear you good else bad
			}
			return true, nil
		}
		r--
		l++
	}
	return true, nil
}
func P3_CheckLowerLeftDiagnal(board [8][8]Piece, from Position, color Colors, king Position, to Position) (bool, error) {
	l := king.Rank - 1
	r := king.File - 1
	for l > from.Rank && r > from.File {

		if board[r][l].Type != Empty {

			return true, nil
		}
		r--
		l--
	}
	l = from.Rank - 1
	r = from.File - 1
	for l >= 0 && r >= 0 {

		if board[r][l].Type != Empty {

			if board[r][l].Type == Queen && board[r][l].Color != color {
				if to.File-to.Rank != from.File-from.Rank {
					return false, nil
				}
				return true, nil

			}
			if board[r][l].Type == Bishop && board[r][l].Color != color {
				if to.File-to.Rank != from.File-from.Rank {
					return false, nil
				}
				return true, nil
				//if you suptact from-from and to -to and got same answear you good else bad
			}
			return true, nil
		}
		r--
		l--
	}
	return true, nil
}

// validate king squire
func ValidateKingSquare(move Move, fen Fen, king Position, enamycolor Colors) (bool, error) {
	color := fen.Board[move.From.File][move.From.Rank].Color

	kingControl, err := CheckEnamyKingControl(king, move.To)
	if err != nil {
		return false, nil
	}
	if !kingControl {
		return false, nil
	}
	//here i check if color is not as same as the plyers
	knightcontrol, err := CheckKnightControl(fen.Board, move.To, color)

	if err != nil {
		return false, err
	}
	if !knightcontrol {
		return false, nil
	}

	vhControl, err := CheckVirHorzControl(fen.Board, move.To, color)
	if err != nil {
		return false, err
	}
	if !vhControl {
		return false, nil
	}

	diagnalControl, err := CheckDiagnalControl(fen.Board, move.To, color)
	if err != nil {
		return false, err
	}
	if !diagnalControl {
		return false, nil
	}

	pawnControl, err := CheckPawnControl(fen.Board, move.To, color)
	if err != nil {
		return false, err
	}
	if !pawnControl {
		return false, nil
	}

	return true, nil
}
func CheckKnightControl(board [8][8]Piece, square Position, color Colors) (bool, error) {
	file := square.File
	rank := square.Rank
	switch {
	case file+2 < 8 && rank+1 < 8 && board[file+2][rank+1].Type == Knight && board[file+2][rank+1].Color != color:
		return false, nil
	case file+2 < 8 && rank-1 > 0 && board[file+2][rank-1].Type == Knight && board[file+2][rank-1].Color != color:
		return false, nil
	case file+1 < 8 && rank-2 > 0 && board[file+1][rank-2].Type == Knight && board[file+1][rank-2].Color != color:
		return false, nil
	case file-1 > 0 && rank-2 > 0 && board[file-1][rank-2].Type == Knight && board[file-1][rank-2].Color != color:
		return false, nil
	case file-2 > 0 && rank-1 > 0 && board[file-2][rank-1].Type == Knight && board[file-2][rank-1].Color != color:
		return false, nil
	case file-2 > 0 && rank+1 < 8 && board[file-2][rank+1].Type == Knight && board[file-2][rank+1].Color != color:
		return false, nil
	case file-1 > 0 && rank+2 < 8 && board[file-1][rank+2].Type == Knight && board[file-1][rank+2].Color != color:
		return false, nil
	case file+1 < 8 && rank+2 < 8 && board[file+1][rank+2].Type == Knight && board[file+1][rank+2].Color != color:
		return false, nil
	}
	return true, nil
}
func CheckVirHorzControl(board [8][8]Piece, square Position, color Colors) (bool, error) {
	file := square.File
	rank := square.Rank

	up := file + 1
	down := file - 1
	right := rank + 1
	left := rank - 1
	for {
		if up > 7 && down <= 0 && right > 7 && left <= 0 {
			return true, nil
		}
		if up < 8 {
			if board[up][rank].Type != Empty {
				if board[up][rank].Type == King {
					up++
					continue
				}
				if board[up][rank].Color != color && board[up][rank].Type == Rook || board[up][rank].Type == Queen {
					return false, nil
				}
				up = 8
			}
			up++
		}
		if down >= 0 {
			if board[down][rank].Type != Empty {
				if board[down][rank].Type == King {
					down--
					continue
				}
				if board[down][rank].Color != color && board[down][rank].Type == Rook || board[down][rank].Type == Queen {
					return false, nil
				}
				down = -1
			}
			down--
		}
		if right < 8 {
			if board[file][right].Type == King {
				right++
				continue
			}
			if board[file][right].Type != Empty {
				if board[file][right].Color != color && board[file][right].Type == Rook || board[file][right].Type == Queen {
					return false, nil
				}
				right = 8
			}
			right++
		}
		if left >= 0 {
			if board[file][left].Type == King {
				left--
				continue
			}
			if board[file][left].Type != Empty {
				if board[file][left].Color != color && board[file][left].Type == Rook || board[file][left].Type == Queen {
					return false, nil
				}
				left = -1
			}
			left--
		}
	}
}
func CheckDiagnalControl(board [8][8]Piece, square Position, color Colors) (bool, error) {
	file := square.File
	rank := square.Rank
	up := file + 1
	down := file - 1
	right := rank + 1
	left := rank - 1
	for up < 8 && right < 8 {
		if board[up][right].Type != Empty {
			if board[up][right].Type == King {
				up++
				right++
				continue
			}
			if board[up][right].Color != color && board[up][right].Type == Bishop || board[up][right].Type == Queen {
				return false, nil
			}
			break
		}
		up++
		right++
	}

	up = file + 1
	left = rank - 1
	for up < 8 && left > 0 {
		if board[up][left].Type != Empty {
			if board[up][left].Type == King {
				up++
				left--
				continue
			}
			if board[up][left].Color != color && board[up][left].Type == Bishop || board[up][left].Type == Queen {
				return false, nil
			}
			break
		}
		up++
		left--
	}

	down = file - 1
	right = rank + 1
	for down > 0 && right < 8 {
		if board[down][right].Type != Empty {
			if board[down][right].Type == King {
				down--
				right++
				continue
			}
			if board[down][right].Color != color && board[down][right].Type == Bishop || board[down][right].Type == Queen {
				return false, nil
			}
			break
		}
		down--
		right++
	}

	down = file - 1
	left = rank - 1
	for down > 0 && left > 0 {
		if board[down][left].Type != Empty {
			if board[down][left].Type == King {
				down--
				left--
				continue
			}
			if board[down][left].Color != color && board[down][left].Type == Bishop || board[down][left].Type == Queen {
				return false, nil
			}
			break
		}
		down--
		left--
	}

	return true, nil
}
func CheckPawnControl(board [8][8]Piece, square Position, color Colors) (bool, error) {
	file := square.File
	rank := square.Rank
	if color == White {
		if file+1 < 8 && rank+1 < 8 && board[file+1][rank+1].Color != color && board[file+1][rank+1].Type == Pawn {
			return false, nil
		}
		if file+1 < 8 && rank-1 > 0 && board[file+1][rank-1].Color != color && board[file+1][rank-1].Type == Pawn {
			return false, nil
		}
	} else {
		if file-1 > 0 && rank+1 < 8 && board[file-1][rank+1].Color != color && board[file-1][rank+1].Type == Pawn {
			return false, nil
		}
		if file-1 > 0 && rank-1 > 0 && board[file-1][rank-1].Color != color && board[file-1][rank-1].Type == Pawn {
			return false, nil
		}
	}
	return true, nil
}

// test this more i may have to fix it
func CheckEnamyKingControl(enamyking, square Position) (bool, error) {
	if math.Abs(float64(enamyking.File)-float64(square.File)) <= 1 || math.Abs(float64(enamyking.Rank)-float64(square.Rank)) <= 1 {
		return false, nil
	}
	return true, nil
}

// true it protected false if not
func CheckIfPieceIsSupported(board [8][8]Piece, square, king Position, color Colors) (bool, error) {
	vh, err := S2_SupportedVerticallyHorizantlly(board, square, color)
	if err != nil {
		return false, nil
	}

	if vh {

		return true, nil
	}
	diagnal, err := S2_SupportedDiagnally(board, square, color)
	if err != nil {
		return false, nil
	}
	if diagnal {

		return true, nil
	}

	knight, err := S2_SupportedByKnight(board, square, color)
	if err != nil {
		return false, nil
	}
	if knight {
		return true, nil
	}
	pawn, err := S2_SupportedByPawn(board, square, color)
	if err != nil {
		return false, nil
	}
	if pawn {
		return true, nil
	}
	if king == square {
		return false, nil
	}
	kingProtact, err := S2_SupportedByKing(square, king)
	if err != nil {
		return false, nil
	}

	if kingProtact {
		return true, nil
	}

	return false, nil
}

// true it protected false if not
/* S2 stands for support all S2 functions will be added to  CheckIfPieceIsSupported function
 */
func S2_SupportedVerticallyHorizantlly(board [8][8]Piece, square Position, color Colors) (bool, error) {
	file := square.File
	rank := square.Rank

	up := file + 1
	down := file - 1
	right := rank + 1
	left := rank - 1
	for {
		if up > 7 && down < 0 && right > 7 && left < 0 {
			return false, nil
		}
		if up < 8 {

			if board[up][rank].Type != Empty {

				if board[up][rank].Color == color && (board[up][rank].Type == Rook || board[up][rank].Type == Queen) {
					return true, nil
				}
				up = 8
			}
			up++
		}
		if down >= 0 {

			if board[down][rank].Type != Empty {
				if board[down][rank].Color == color && (board[down][rank].Type == Rook || board[down][rank].Type == Queen) {
					return true, nil
				}
				down = -1
			}
			down--
		}
		if right < 8 {

			if board[file][right].Type != Empty {
				if board[file][right].Color == color && (board[file][right].Type == Rook || board[file][right].Type == Queen) {
					return true, nil
				}
				right = 8
			}
			right++
		}
		if left >= 0 {

			if board[file][left].Type != Empty {

				if board[file][left].Color == color && (board[file][left].Type == Rook || board[file][left].Type == Queen) {
					return true, nil
				}
				left = -1
			}
			left--
		}
	}
}
func S2_SupportedDiagnally(board [8][8]Piece, square Position, color Colors) (bool, error) {
	file := square.File
	rank := square.Rank
	up := file + 1
	down := file - 1
	right := rank + 1
	left := rank - 1
	for up < 8 && right < 8 {
		if board[up][right].Type != Empty {

			if board[up][right].Color == color && (board[up][right].Type == Bishop || board[up][right].Type == Queen) {

				return true, nil
			}
			break
		}
		up++
		right++
	}

	up = file + 1
	left = rank - 1
	for up < 8 && left > 0 {
		if board[up][left].Type != Empty {

			if board[up][left].Color == color && (board[up][left].Type == Bishop || board[up][left].Type == Queen) {
				return true, nil
			}
			break
		}
		up++
		left--
	}

	down = file - 1
	right = rank + 1
	for down > 0 && right < 8 {
		if board[down][right].Type != Empty {

			if board[down][right].Color == color && (board[down][right].Type == Bishop || board[down][right].Type == Queen) {
				return true, nil
			}
			break
		}
		down--
		right++
	}

	down = file - 1
	left = rank - 1
	for down > 0 && left > 0 {
		if board[down][left].Type != Empty {

			if board[down][left].Color == color && (board[down][left].Type == Bishop || board[down][left].Type == Queen) {
				return true, nil
			}
			break
		}
		down--
		left--
	}

	return false, nil
}
func S2_SupportedByKnight(board [8][8]Piece, square Position, color Colors) (bool, error) {
	file := square.File
	rank := square.Rank

	switch {
	case file+2 < 8 && rank+1 < 8 && board[file+2][rank+1].Type == Knight && board[file+2][rank+1].Color == color:
		return true, nil
	case file+2 < 8 && rank-1 > 0 && board[file+2][rank-1].Type == Knight && board[file+2][rank-1].Color == color:
		return true, nil
	case file+1 < 8 && rank-2 > 0 && board[file+1][rank-2].Type == Knight && board[file+1][rank-2].Color == color:
		return true, nil
	case file-1 > 0 && rank-2 > 0 && board[file-1][rank-2].Type == Knight && board[file-1][rank-2].Color == color:
		return true, nil
	case file-2 > 0 && rank-1 > 0 && board[file-2][rank-1].Type == Knight && board[file-2][rank-1].Color == color:
		return true, nil
	case file-2 > 0 && rank+1 < 8 && board[file-2][rank+1].Type == Knight && board[file-2][rank+1].Color == color:
		return true, nil
	case file-1 > 0 && rank+2 < 8 && board[file-1][rank+2].Type == Knight && board[file-1][rank+2].Color == color:
		return true, nil
	case file+1 < 8 && rank+2 < 8 && board[file+1][rank+2].Type == Knight && board[file+1][rank+2].Color == color:
		return true, nil
	}
	return false, nil
}
func S2_SupportedByPawn(board [8][8]Piece, square Position, color Colors) (bool, error) {
	file := square.File
	rank := square.Rank
	if color == Black {
		if file+1 < 8 && rank+1 < 8 && board[file+1][rank+1].Color == color && board[file+1][rank+1].Type == Pawn {
			return true, nil
		}
		if file+1 < 8 && rank-1 > 0 && board[file+1][rank-1].Color == color && board[file+1][rank-1].Type == Pawn {
			return true, nil
		}
	} else {
		if file-1 > 0 && rank+1 < 8 && board[file-1][rank+1].Color == color && board[file-1][rank+1].Type == Pawn {
			return true, nil
		}
		if file-1 > 0 && rank-1 > 0 && board[file-1][rank-1].Color == color && board[file-1][rank-1].Type == Pawn {
			return true, nil
		}
	}
	return false, nil
}
func S2_SupportedByKing(square, king Position) (bool, error) {

	if math.Abs(float64(king.File)-float64(square.File)) <= 1 && math.Abs(float64(king.Rank)-float64(square.Rank)) <= 1 {

		return true, nil

	}
	return false, nil
}

func ValidateLegalCastiling(board [8][8]Piece, king Position, castil string, castilRight CastlingRights) (bool, error) {
	switch {
	case castil == "K" && castilRight.WhiteKingSide:
		return C2_ValidatCastilWhiteKingSide(board, king)
	case castil == "Q" && castilRight.WhiteQueenSide:
		return C2_ValidatCastilWhiteQueenSide(board, king)
	case castil == "k" && castilRight.BlackKingSide:
		return C2_ValidatCastilBlackKingSide(board, king)
	case castil == "q" && castilRight.BlackQueenSide:
		return C2_ValidatCastilBlackQueenSide(board, king)
	default:
		return false, game_errors.ErrInvalidCastlingRights
	}
}

/*
C2 stantds for Castling all C2 functions will be added to ValidateLegalCastiling function
as you see there is CheckIfPieceIsSupported used in here its way to check if this square is held by an enamy piece
*/
func C2_ValidatCastilWhiteKingSide(board [8][8]Piece, king Position) (bool, error) {
	if board[0][7].Type != Rook || board[0][4].Type != King {
		return false, nil
	}

	g1 := &Position{
		File: 0,
		Rank: 6,
	}
	if board[g1.File][g1.Rank].Type != Empty {
		return false, nil
	}
	isG1Supported, err := CheckIfPieceIsSupported(board, *g1, king, 1)
	if err != nil {
		return false, err
	}
	if isG1Supported {
		return false, nil
	}
	f1 := &Position{
		File: 0,
		Rank: 5,
	}
	if board[f1.File][f1.Rank].Type != Empty {
		return false, nil
	}
	isF1Supported, err := CheckIfPieceIsSupported(board, *f1, king, 1)
	if err != nil {
		return false, err
	}
	if isF1Supported {
		return false, err
	}
	return true, nil
}
func C2_ValidatCastilWhiteQueenSide(board [8][8]Piece, king Position) (bool, error) {
	if board[0][0].Type != Rook || board[0][4].Type != King {
		return false, nil
	}
	c1 := &Position{
		File: 0,
		Rank: 2,
	}
	if board[c1.File][c1.Rank].Type != Empty {

		return false, nil
	}
	if board[c1.File][c1.Rank-1].Type != Empty {

		return false, nil
	}

	isC1Supported, err := CheckIfPieceIsSupported(board, *c1, king, 1)
	if err != nil {
		return false, err
	}
	if isC1Supported {
		return false, nil
	}
	d1 := &Position{
		File: 0,
		Rank: 3,
	}
	if board[d1.File][d1.Rank].Type != Empty {
		return false, nil
	}
	isD1Supported, err := CheckIfPieceIsSupported(board, *d1, king, 1)
	if err != nil {
		return false, err
	}
	if isD1Supported {
		return false, nil
	}
	return true, nil
}
func C2_ValidatCastilBlackKingSide(board [8][8]Piece, king Position) (bool, error) {
	if board[7][7].Type != Rook || board[7][4].Type != King {
		return false, nil
	}
	g8 := &Position{
		File: 7,
		Rank: 6,
	}
	if board[g8.File][g8.Rank].Type != Empty {
		return false, nil
	}
	isG8Supported, err := CheckIfPieceIsSupported(board, *g8, king, 0)
	if err != nil {
		return false, err
	}
	if isG8Supported {
		return false, nil
	}
	f8 := &Position{
		File: 7,
		Rank: 5,
	}
	if board[f8.File][f8.Rank].Type != Empty {
		return false, nil
	}
	isF8Supported, err := CheckIfPieceIsSupported(board, *f8, king, 0)
	if err != nil {
		return false, err
	}
	if board[f8.File][f8.Rank].Type != Empty {
		return false, nil
	}
	if isF8Supported {

		return false, nil
	}
	return true, nil
}
func C2_ValidatCastilBlackQueenSide(board [8][8]Piece, king Position) (bool, error) {
	if board[7][0].Type != Rook || board[7][4].Type != King {

		return false, nil
	}
	c8 := &Position{
		File: 7,
		Rank: 2,
	}

	if board[c8.File][c8.Rank-1].Type != Empty {
		return false, nil
	}

	if board[c8.File][c8.Rank].Type != Empty {
		return false, nil
	}
	isC8Supported, err := CheckIfPieceIsSupported(board, *c8, king, 0)
	if err != nil {
		return false, err
	}
	if isC8Supported {
		return false, nil
	}
	d8 := &Position{
		File: 7,
		Rank: 3,
	}
	if board[d8.File][d8.Rank].Type != Empty {
		return false, nil
	}
	isD8Supported, err := CheckIfPieceIsSupported(board, *d8, king, 0)
	if err != nil {
		return false, err
	}
	if isD8Supported {
		return false, nil
	}
	return true, nil
}

// true if king in check false is not
func AreYouInCheck(board [8][8]Piece, king Position) (bool, error) {
	file := king.File
	rank := king.Rank

	color := board[file][rank].Color ^ 1

	isItCheck, err := CheckIfPieceIsSupported(board, king, king, color)
	if err != nil {
		return false, err
	}
	if isItCheck {

		return true, nil
	}
	return false, nil
}

/*
func AreYouInCheck(board [8][8]Piece, king Position) (bool, []Position, error) {
	file := king.File
	rank := king.Rank

	color := board[file][rank].Color ^ 1

	pos, err := CheckIfCheckedDiagnaly(board, king, color)
	if err != nil {
		return false, nil, err
	}
	return false, nil, nil
}

func CheckIfCheckedHorzVirt(board [8][8]Piece, square Position, color Colors) ([]Position, error) {
	file := square.File
	rank := square.Rank

	var positions []Position

	up := file + 1
	down := file - 1
	right := rank + 1
	left := rank - 1
	for {
		if up > 7 && down < 0 && right > 7 && left < 0 {
			return nil, nil
		}
		if up < 8 {
			positions = append(positions, Position{
				File: up,
				Rank: rank,
			})
			if board[up][rank].Type != Empty {

				if board[up][rank].Color == color && board[up][rank].Type == Rook || board[up][rank].Type == Queen {
					return positions, nil
				}
				up = 8
			}
			up++
		}
		positions = positions[:0]
		if down >= 0 {
			positions = append(positions, Position{
				File: down,
				Rank: rank,
			})
			if board[down][rank].Type != Empty {
				if board[down][rank].Color == color && board[down][rank].Type == Rook || board[down][rank].Type == Queen {
					return positions, nil
				}
				down = -1
			}
			down--
		}
		positions = positions[:0]
		if right < 8 {
			positions = append(positions, Position{
				File: file,
				Rank: right,
			})
			if board[file][right].Type != Empty {
				if board[file][right].Color == color && board[file][right].Type == Rook || board[file][right].Type == Queen {
					return positions, nil
				}
				right = 8
			}
			right++
		}
		positions = positions[:0]
		if left >= 0 {
			positions = append(positions, Position{
				File: file,
				Rank: left,
			})
			if board[file][left].Type != Empty {

				if board[file][left].Color == color && board[file][left].Type == Rook || board[file][left].Type == Queen {
					return positions, nil
				}
				left = -1
			}
			left--
		}
	}
}
func CheckIfCheckedDiagnaly(board [8][8]Piece, square Position, color Colors) ([]Position, error) {
	file := square.File
	rank := square.Rank
	up := file + 1
	down := file - 1
	right := rank + 1
	left := rank - 1
	var positions []Position
	for up < 8 && right < 8 {
		positions = append(positions, Position{
			File: up,
			Rank: right,
		})
		if board[up][right].Type != Empty {

			if board[up][right].Color == color && board[up][right].Type == Bishop || board[up][right].Type == Queen {
				return positions, nil
			}
			break
		}
		up++
		right++
	}
	positions = positions[:0]
	up = file + 1
	left = rank - 1
	for up < 8 && left > 0 {
		positions = append(positions, Position{
			File: up,
			Rank: left,
		})
		if board[up][left].Type != Empty {

			if board[up][left].Color == color && board[up][left].Type == Bishop || board[up][left].Type == Queen {
				return positions, nil
			}
			break
		}
		up++
		left--
	}
	positions = positions[:0]
	down = file - 1
	right = rank + 1
	for down > 0 && right < 8 {
		positions = append(positions, Position{
			File: down,
			Rank: right,
		})
		if board[down][right].Type != Empty {

			if board[down][right].Color == color && board[down][right].Type == Bishop || board[down][right].Type == Queen {
				return positions, nil
			}
			break
		}
		down--
		right++
	}
	positions = positions[:0]
	down = file - 1
	left = rank - 1
	for down > 0 && left > 0 {
		positions = append(positions, Position{
			File: up,
			Rank: right,
		})
		if board[down][left].Type != Empty {

			if board[down][left].Color == color && board[down][left].Type == Bishop || board[down][left].Type == Queen {
				return positions, nil
			}
			break
		}
		down--
		left--
	}

	return nil, nil
}
*/
