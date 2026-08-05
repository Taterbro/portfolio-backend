-- name: QueryJournals :many
SELECT *
FROM journals
ORDER BY createdAt DESC;

-- name: AddJournal :one
INSERT INTO journals (
    title,
    media,
    body,
    tags,
    mood
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: QueryJournal :one
SELECT *
FROM journals
WHERE id = $1;

-- name: UpdateJournal :one
UPDATE journals
SET title = $1,
    media = $2,
    body = $3,
    tags = $4,
    mood = $5
WHERE id = $6
RETURNING *;

-- name: ResetJournalTags :exec
UPDATE journals
SET tags = $1
WHERE id = $2;

-- name: DeleteJournal :execrows
DELETE FROM journals
WHERE id = $1;
