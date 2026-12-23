-- +goose Up
CREATE TABLE games (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    white_id UUID REFERENCES users(id),
    black_id UUID REFERENCES users(id),

    status TEXT NOT NULL DEFAULT 'waiting'
        CHECK (status IN ('waiting', 'active', 'finished', 'aborted')),

    result TEXT DEFAULT NULL
        CHECK (result IN ('1-0', '0-1', '1/2-1/2')),

    initial_fen TEXT NOT NULL DEFAULT
        'rnbqkbnr/pppppppp/8/8/8/8/PPPPPPPP/RNBQKBNR w KQkq - 0 1',

    current_fen TEXT,

    time_control_ms BIGINT NOT NULL,
    increment_ms BIGINT NOT NULL DEFAULT 0,

    white_time_ms BIGINT NOT NULL,
    black_time_ms BIGINT NOT NULL,

    turn_started_at TIMESTAMPTZ,

    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    ended_at TIMESTAMPTZ
);

-- +goose Down
DROP TABLE games;