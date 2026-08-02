package featured

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Taterbro/portfolio-backend/internal/api"
	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/db/models"
	"github.com/Taterbro/portfolio-backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type Handler struct {
	cfg *config.Config
	db  *sql.DB
}

func NewHandler(cfg *config.Config, db *sql.DB) *Handler {
	return &Handler{cfg: cfg, db: db}
}

type AddProjectRequest struct {
	LiveURL     string   `json:"liveUrl" binding:"omitempty,url"`
	GithubURL   string   `json:"githubUrl" binding:"omitempty,url"`
	Thumbnail   string   `json:"thumbnail" binding:"required,url"`
	Name        string   `json:"name" binding:"required,min=2,max=100"`
	Description string   `json:"description" binding:"required,min=10"`
	Tags        []string `json:"tags"`
}

func (h Handler) AddProject(c *gin.Context) {
	var req AddProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid body", errs)
		return
	}
	q := models.New(h.db)
	params := models.AddFeaturedProjectParams{
		Liveurl: sql.NullString{
			String: req.LiveURL,
			Valid:  req.LiveURL != "",
		},
		Githuburl: sql.NullString{
			String: req.GithubURL,
			Valid:  req.GithubURL != "",
		},
		Thumbnail:   req.Thumbnail,
		Name:        req.Name,
		Description: req.Description,
		Tags:        req.Tags,
	}
	added, err := q.AddFeaturedProject(c, params)
	if err != nil {
		slog.Error("error adding featured project", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while adding featured project", nil)
		return
	}
	api.Success(c, http.StatusCreated, added)
}

func (h Handler) GetProjects(c *gin.Context) {
	q := models.New(h.db)
	all, err := q.QueryFeaturedProjects(c)
	if err != nil {
		slog.Error("error querying featured projects", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	api.Success(c, http.StatusOK, all)
}

func (h Handler) DeleteProject(c *gin.Context) {
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a project id", nil)
		return
	}
	rowsAffected, err := q.DeleteFeaturedProject(c, id)
	if err != nil {
		slog.Error("error deleting featured project", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	if rowsAffected == 0 {
		api.Error(c, http.StatusNotFound, "couldn't find that project", nil)
		return
	}
	api.Success(c, http.StatusOK, nil)
}

type UpdateProjectRequest struct {
	LiveURL     *string   `json:"liveUrl"`
	GithubURL   *string   `json:"githubUrl"`
	Thumbnail   *string   `json:"thumbnail"`
	Name        *string   `json:"name"`
	Description *string   `json:"description"`
	Tags        *[]string `json:"tags"`
}

func (h Handler) EditProject(c *gin.Context) {
	var req UpdateProjectRequest
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a project id", nil)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid request body", errs)
		return
	}
	proj, err := q.QueryFeaturedProject(c, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that project", nil)
			return
		}
		slog.Error("error querying featured project", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}

	liveUrl := req.LiveURL
	if liveUrl == nil {
		if proj.Liveurl.Valid {
			liveUrl = &proj.Liveurl.String
		} else {
			s := ""
			liveUrl = &s
		}
	}
	githubUrl := req.GithubURL
	if githubUrl == nil {
		if proj.Githuburl.Valid {
			githubUrl = &proj.Githuburl.String
		} else {
			s := ""
			githubUrl = &s
		}
	}
	thumbnail := req.Thumbnail
	if thumbnail == nil {
		thumbnail = &proj.Thumbnail
	}
	name := req.Name
	if name == nil {
		name = &proj.Name
	}
	description := req.Description
	if description == nil {
		description = &proj.Description
	}
	tags := req.Tags
	if tags == nil {
		tags = &proj.Tags
	}

	full := AddProjectRequest{
		LiveURL:     *liveUrl,
		GithubURL:   *githubUrl,
		Thumbnail:   *thumbnail,
		Name:        *name,
		Description: *description,
		Tags:        *tags,
	}
	validate := validator.New()
	if err := validate.Struct(full); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid fields", errs)
		return
	}

	params := models.UpdateFeaturedProjectParams{
		Liveurl: sql.NullString{
			String: full.LiveURL,
			Valid:  full.LiveURL != "",
		},
		Githuburl: sql.NullString{
			String: full.GithubURL,
			Valid:  full.GithubURL != "",
		},
		Thumbnail:   full.Thumbnail,
		Name:        full.Name,
		Description: full.Description,
		Tags:        full.Tags,
		ID:          id,
	}
	updated, err := q.UpdateFeaturedProject(c, params)
	if err != nil {
		slog.Error("error editing featured project", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while editing featured project", nil)
		return
	}
	api.Success(c, http.StatusOK, updated)
}

type resetTagsRequest struct {
	Tags []string `json:"tags"`
}

func (h Handler) ResetTags(c *gin.Context) {
	var req resetTagsRequest
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a project id", nil)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid request body", errs)
		return
	}
	if _, err := q.QueryFeaturedProject(c, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that project", nil)
			return
		}
		slog.Error("error querying featured project", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	params := models.ResetFeaturedProjectTagsParams{
		Tags: req.Tags,
		ID:   id,
	}
	if err := q.ResetFeaturedProjectTags(c, params); err != nil {
		slog.Error("error resetting tags", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while editing featured project", nil)
		return
	}
	api.Success(c, http.StatusOK, nil)
}
