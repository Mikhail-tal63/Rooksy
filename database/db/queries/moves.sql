-- name: CreateMove :exec
INSERT INTO moves(
    ply,
    game_id,
    player_id,
    from_square,
    to_square,
    fen_after
    
)VALUES(
    $1,$2,$3,$4,$5,$6
);