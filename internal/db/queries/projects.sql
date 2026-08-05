-- name: AddProject :one
INSERT INTO projects (
    project_name,
    project_year,
    project_date,
    project_link,
    project_link_text
) VALUES (
    $1, $2, $3, $4, $5
) RETURNING *;

-- name: QueryProjects :many
SELECT *
FROM projects
ORDER BY project_date DESC;

-- name: DeleteProject :execrows
DELETE FROM projects
WHERE id = $1;

-- name: QueryProject :one
SELECT *
FROM projects
WHERE id = $1;

-- name: UpdateProject :one
UPDATE projects
SET project_name = $1,
    project_year = $2,
    project_date = $3,
    project_link = $4,
    project_link_text = $5
WHERE id = $6
RETURNING *;
