package gamerepository

import (
	"context"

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

func (r *GameRepository) CreateGame(ctx context.Context, game database.CreateGameParams) (*database.Game, error) {
	storedGame, err := r.query.CreateGame(ctx, game)
	if err != nil {
		return nil, err
	}
	return &storedGame, nil
}
