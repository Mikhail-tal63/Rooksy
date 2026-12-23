package gamerepository

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	database "github.com/Mikhail-Tal63/Rooksy/database/db"
)

type GameRepository struct {
	query *database.Queries
}

func NewGameRepository(q *database.Queries) *GameRepository {
	return &GameRepository{
		query: q,
	}
}
func (r *GameRepository) WithTx(tx pgx.Tx) *GameRepository {
	return &GameRepository{
		query: r.query.WithTx(tx),
	}
}
func (r *GameRepository) CreateGame(ctx context.Context, game database.CreateGameParams) (*database.Game, error) {
	storedGame, err := r.query.CreateGame(ctx, game)
	if err != nil {
		return nil, err
	}
	return &storedGame, nil
}

func (r *GameRepository) CreateGameByLink(ctx context.Context, game database.CreateGameByLinkParams) (uuid.UUID, error) {
	createrID, err := r.query.CreateGameByLink(ctx, game)
	if err != nil {
		return createrID, err
	}
	return createrID, nil
}
func (r *GameRepository) JoinGameByLink(ctx context.Context, game database.JoinGameByLinkParams) (*database.Game, error) {
	createrID, err := r.query.JoinGameByLink(ctx, game)
	if err != nil {
		return nil, err
	}

	return &createrID, nil
}

func (r *GameRepository) GetGameByID(ctx context.Context, id uuid.UUID) (*database.Game, error) {
	game, err := r.query.GetGameByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &game, nil
}

func (r *GameRepository) MakeMove(ctx context.Context, changes database.MakeMoveParams) (*database.Game, error) {
	game, err := r.query.MakeMove(ctx, changes)
	if err != nil {
		return nil, err
	}
	return &game, nil
}

func (r *GameRepository) CreateMove(ctx context.Context, move database.CreateMoveParams) error {
	err := r.query.CreateMove(ctx, move)
	if err != nil {
		return err
	}
	return nil
}
