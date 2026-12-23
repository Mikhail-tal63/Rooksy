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

-- name: CreateGameByLink :one
INSERT INTO games(
    white_id,
    time_control_ms,
    white_time_ms,
    black_time_ms,
    turn_started_at
    
)VALUES(
    $1,
    $2,
    $3,
    $4,
    $5
   
)
RETURNING id;

-- name: JoinGameByLink :one
UPDATE games
SET black_id = $1,
    status = 'active',
    started_at = NOW()
WHERE id = $2
AND status = 'waiting'
AND black_id IS NULL
AND white_id <> $1
RETURNING *;

-- name: GetGameByID :one
SELECT * FROM games WHERE id =$1;


-- name: MakeMove :one
UPDATE games
SET current_fen = $1,
    white_time_ms = $2,
    black_time_ms = $3,
    turn_started_at = NOW()
WHERE id = $4
    AND status = 'active'
    AND black_id IS NOT NULL
    AND white_id IS NOT NULL
    AND (white_id = $5 OR black_id = $5)
RETURNING *;
