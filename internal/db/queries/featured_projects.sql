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
