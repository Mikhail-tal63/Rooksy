-- +goose Up
CREATE TABLE moves (
    game_id UUID NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    ply INTEGER NOT NULL CHECK (ply > 0),

    player_id UUID NOT NULL REFERENCES users(id),

    from_square VARCHAR(2) NOT NULL,
    to_square VARCHAR(2) NOT NULL,

    promotion CHAR(1),
    fen_after TEXT NOT NULL,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    PRIMARY KEY (game_id, ply),

    CONSTRAINT valid_from_square CHECK (from_square ~ '^[a-h][1-8]$'),
    CONSTRAINT valid_to_square CHECK (to_square ~ '^[a-h][1-8]$'),
    CONSTRAINT valid_promotion CHECK (promotion IN ('q', 'r', 'b', 'n')),
    CONSTRAINT different_squares CHECK (from_square <> to_square)
);

-- +goose Down
DROP TABLE moves;