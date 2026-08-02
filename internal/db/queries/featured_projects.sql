-- name: AddFeaturedProject :one
INSERT INTO featured_projects (
    liveUrl,
    githubUrl,
    thumbnail,
    name,
    description,
    tags
) VALUES (
    $1, $2, $3, $4, $5, $6
) RETURNING *;

-- name: QueryFeaturedProjects :many
SELECT *
FROM featured_projects;

-- name: QueryFeaturedProject :one
SELECT *
FROM featured_projects
WHERE id = $1;

-- name: DeleteFeaturedProject :execrows
DELETE FROM featured_projects
WHERE id = $1;

-- name: UpdateFeaturedProject :one
UPDATE featured_projects
SET liveUrl = $1,
    githubUrl = $2,
    thumbnail = $3,
    name = $4,
    description = $5,
    tags = $6
WHERE id = $7
RETURNING *;

-- name: ResetFeaturedProjectTags :exec
UPDATE featured_projects
SET tags = $1
WHERE id = $2;
