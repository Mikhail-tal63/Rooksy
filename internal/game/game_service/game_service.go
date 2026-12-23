package gameservice

import (
	"context"
	"time"

	database "github.com/Mikhail-Tal63/Rooksy/database/db"
	gameDTO "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	game "github.com/Mikhail-Tal63/Rooksy/internal/game/game_engine"
	gamehelpers "github.com/Mikhail-Tal63/Rooksy/internal/game/game_helpers"
	gamerepository "github.com/Mikhail-Tal63/Rooksy/internal/game/game_repository"
	"github.com/Mikhail-Tal63/Rooksy/util"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type GameService struct {
	Repository gamerepository.GameRepository
	pool       *pgxpool.Pool
}

func NewGameService(Repo gamerepository.GameRepository, pool *pgxpool.Pool) *GameService {
	return &GameService{
		Repository: Repo,
		pool:       pool,
	}
}

func (s *GameService) CreateGameByLink(ctx context.Context, payload gameDTO.CreateGameByLinkPayload, userId uuid.UUID) (uuid.UUID, error) {
	game := database.CreateGameByLinkParams{
		WhiteID:       util.ConvertUUIDToPGUUID(userId),
		TimeControlMs: payload.TimeControlMs,
		WhiteTimeMs:   payload.WhiteTimeMs,
		BlackTimeMs:   payload.BlackTimeMs,
		TurnStartedAt: pgtype.Timestamptz{
			Time:  time.Now(),
			Valid: true,
		},
	}

	id, err := s.Repository.CreateGameByLink(ctx, game)
	if err != nil {
		return id, err
	}

	return id, err
}
func (s *GameService) JoinGameByLink(ctx context.Context, payload gameDTO.JoinGameByLinkPayload) (*database.Game, error) {

	game := database.JoinGameByLinkParams{
		BlackID: util.ConvertUUIDToPGUUID(payload.BlackID),
		ID:      payload.ID,
	}

	join, err := s.Repository.JoinGameByLink(ctx, game)
	if err != nil {

		return nil, err
	}

	return join, nil
}

func (s *GameService) MakeMove(ctx context.Context, move gameDTO.MakeMovePayload) (*database.Game, error) {
	oldgame, err := s.Repository.GetGameByID(ctx, move.Id)
	if err != nil {
		return nil, err
	}

	fen, fromTo, err := game.SubmitMove(oldgame.CurrentFen, move.Board)
	if err != nil {
		return nil, err
	}
	stringFen, err := gamehelpers.CreateFEN(fen)
	if err != nil {
		return nil, err
	}
	clock, err := CreateClock(*oldgame, *fen)
	if err != nil {
		return nil, err
	}

	store := database.MakeMoveParams{
		CurrentFen:  stringFen,
		WhiteTimeMs: clock.WhiteTime.Milliseconds(),
		BlackTimeMs: clock.BlackTime.Milliseconds(),
		ID:          oldgame.ID,
	}

	// moves
	var player_id uuid.UUID = uuid.UUID(oldgame.WhiteID.Bytes)
	if fen.ActiveColor == 0 {
		player_id = uuid.UUID(oldgame.BlackID.Bytes)
	}
	from, to, err := GetStrinfyedMoves(fromTo)
	if err != nil {
		return nil, err
	}

	newFenString, err := gamehelpers.CreateFEN(fen)
	if err != nil {
		return nil, err
	}

	createdMove := database.CreateMoveParams{
		Ply:        int32(fen.FullmoveCount),
		GameID:     move.Id,
		PlayerID:   player_id,
		FromSquare: from,
		ToSquare:   to,
		FenAfter:   newFenString,
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	repo := s.Repository.WithTx(tx)

	if err := repo.CreateMove(ctx, createdMove); err != nil {
		return nil, err
	}

	update, err := repo.MakeMove(ctx, store)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return update, nil
}
