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
