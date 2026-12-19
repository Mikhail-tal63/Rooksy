-- +goose Up
ALTER TABLE games
    ALTER COLUMN current_fen SET DEFAULT
        'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1';

UPDATE games
SET current_fen = initial_fen
WHERE current_fen IS NULL;

ALTER TABLE games
    ALTER COLUMN current_fen SET NOT NULL;

-- +goose Down
ALTER TABLE games
    ALTER COLUMN current_fen DROP DEFAULT,
    ALTER COLUMN current_fen DROP NOT NULL;