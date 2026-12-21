-- name: GetTokenByHash :one
SELECT id, user_id, token_hash, expires_at, created_at FROM Refresh_Tokens
WHERE token_hash = $1;

-- name: CheckExistsTokenByHash :one
    SELECT EXISTS(
        SELECT 1
        FROM Refresh_Tokens
        WHERE token_hash=$1
    );

-- name: AddToken :one
INSERT INTO Refresh_Tokens(id, user_id, token_hash, expires_at)
    VALUES ($1, $2, $3, $4)
        RETURNING id, user_id, token_hash, expires_at, created_at;

-- name: RotateTokenByHash :execresult
UPDATE Refresh_Tokens
    SET token_hash=$2, expires_at=$3 WHERE token_hash=$1;

-- name: RevokeTokenByHash :execresult
DELETE FROM Refresh_Tokens
WHERE token_hash=$1;

-- name: RevokeTokensByUserID :execresult
DELETE FROM Refresh_Tokens
WHERE user_id=$1;