-- name: GetTaskByID :one
SELECT id, agent_id, status, command, args, exec_ms, created_at FROM Tasks
    WHERE id=$1;

-- name: GetTasksByAgentID :many
SELECT id, agent_id, status, command, args, exec_ms, created_at FROM Tasks
    WHERE agent_id=$1;

-- name: NextTaskByAgentID :one
SELECT id, agent_id, status, command, args, exec_ms, created_at FROM Tasks
    WHERE agent_id=$1 AND status='pending'
        ORDER BY created_at ASC LIMIT 1;

-- name: CreateTask :one
INSERT INTO Tasks (id, agent_id, status, command, args, exec_ms)
    VALUES ($1, $2, $3, $4, $5, $6)
        RETURNING id, agent_id, status, command, args, exec_ms, created_at;

-- name: EditStatusTaskByID :execresult
UPDATE Tasks
    SET status=$2 WHERE id=$1;

-- name: EditExecuteTaskByID :execresult
UPDATE Tasks
    SET status=$2, exec_ms=$3 WHERE id=$1;

-- name: DeleteTaskByID :execresult
DELETE FROM Tasks
    WHERE id=$1;