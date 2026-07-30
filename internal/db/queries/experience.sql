-- name: QueryExperiences :many
SELECT *
FROM work_experience;

-- name: QueryExperience :one
SELECT *
FROM work_experience
WHERE id = $1;