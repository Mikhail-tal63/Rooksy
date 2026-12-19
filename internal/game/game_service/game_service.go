package gameservice

import (
	"context"
	"time"

	database "github.com/Mikhail-Tal63/Rooksy/database/db"
	gameDTO "github.com/Mikhail-Tal63/Rooksy/internal/game/game_DTO"
	gamerepository "github.com/Mikhail-Tal63/Rooksy/internal/game/game_repository"
	"github.com/Mikhail-Tal63/Rooksy/util"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

type GameService struct {
	Repository gamerepository.GameRepository
}

func NewGameService(Repo gamerepository.GameRepository) *GameService {
	return &GameService{
		Repository: Repo,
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
