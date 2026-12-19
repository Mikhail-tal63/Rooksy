-- name: CreateGame :one

INSERT INTO games(
    white_id,
    black_id,
    time_control_ms,
    white_time_ms,
    black_time_ms,
    turn_started_at,
    started_at
)VALUES(
    $1,
    $2,
    $3,
    $4,
    $5,
    $6,
    $7
)
RETURNING *;