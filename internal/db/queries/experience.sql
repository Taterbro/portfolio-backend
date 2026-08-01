-- name: QueryExperiences :many
SELECT *
FROM work_experience;

-- name: QueryExperience :one
SELECT *
FROM work_experience
WHERE id = $1;

-- name: AddWorkExperience :one
INSERT INTO work_experience (
    date,
    frontendDate,
    companyName,
    role,
    tags,
    description,
    companyWebsite
) VALUES (
    $1, $2, $3, $4, $5, $6, $7
) RETURNING *;

-- name: ResetExperienceTags :exec
UPDATE work_experience
SET tags = $1
WHERE id = $2;

-- name: UpdateExperience :one
UPDATE work_experience
SET date = $1,
    frontendDate = $2,
    companyName = $3,
    role = $4,
    tags = $5,
    description = $6,
    companyWebsite = $7
WHERE id = $8
RETURNING *;