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