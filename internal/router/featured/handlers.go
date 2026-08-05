package featured

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/Taterbro/portfolio-backend/internal/api"
	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/db/models"
	"github.com/Taterbro/portfolio-backend/internal/utils"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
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
	file, err := c.FormFile("thumbnail")
	if err != nil {
		api.Error(c, http.StatusBadRequest, "thumbnail is required", nil)
		return
	}

	name := strings.TrimSpace(c.PostForm("name"))
	description := strings.TrimSpace(c.PostForm("description"))
	liveUrl := c.PostForm("liveUrl")
	githubUrl := c.PostForm("githubUrl")
	tags := c.PostFormArray("tags")

	validate := validator.New()
	if err := validate.Var(name, "required,min=2,max=100"); err != nil {
		api.Error(c, http.StatusBadRequest, "name must be between 2 and 100 characters", nil)
		return
	}
	if err := validate.Var(description, "required,min=10"); err != nil {
		api.Error(c, http.StatusBadRequest, "description must be at least 10 characters", nil)
		return
	}
	if liveUrl != "" {
		if err := validate.Var(liveUrl, "url"); err != nil {
			api.Error(c, http.StatusBadRequest, "liveUrl must be a valid URL", nil)
			return
		}
	}
	if githubUrl != "" {
		if err := validate.Var(githubUrl, "url"); err != nil {
			api.Error(c, http.StatusBadRequest, "githubUrl must be a valid URL", nil)
			return
		}
	}

	if err := os.MkdirAll("uploads", 0o755); err != nil {
		slog.Error("error creating uploads directory", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	filename := uuid.NewString() + filepath.Ext(file.Filename)
	path := filepath.Join("uploads", filename)
	if err := c.SaveUploadedFile(file, path); err != nil {
		slog.Error("error saving thumbnail", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while uploading thumbnail", nil)
		return
	}

	q := models.New(h.db)
	params := models.AddFeaturedProjectParams{
		Liveurl: sql.NullString{
			String: liveUrl,
			Valid:  liveUrl != "",
		},
		Githuburl: sql.NullString{
			String: githubUrl,
			Valid:  githubUrl != "",
		},
		Thumbnail:   "/uploads/" + filename,
		Name:        name,
		Description: description,
		Tags:        tags,
	}
	added, err := q.AddFeaturedProject(c, params)
	if err != nil {
		os.Remove(path)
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

func (h Handler) EditProject(c *gin.Context) {
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a project id", nil)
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

	name := strings.TrimSpace(c.PostForm("name"))
	if name == "" {
		name = proj.Name
	}
	description := strings.TrimSpace(c.PostForm("description"))
	if description == "" {
		description = proj.Description
	}
	liveUrl := c.PostForm("liveUrl")
	if liveUrl == "" {
		liveUrl = proj.Liveurl.String
	}
	githubUrl := c.PostForm("githubUrl")
	if githubUrl == "" {
		githubUrl = proj.Githuburl.String
	}
	tags := c.PostFormArray("tags")
	if len(tags) == 0 {
		tags = proj.Tags
	}

	validate := validator.New()
	if err := validate.Var(name, "required,min=2,max=100"); err != nil {
		api.Error(c, http.StatusBadRequest, "name must be between 2 and 100 characters", nil)
		return
	}
	if err := validate.Var(description, "required,min=10"); err != nil {
		api.Error(c, http.StatusBadRequest, "description must be at least 10 characters", nil)
		return
	}
	if liveUrl != "" {
		if err := validate.Var(liveUrl, "url"); err != nil {
			api.Error(c, http.StatusBadRequest, "liveUrl must be a valid URL", nil)
			return
		}
	}
	if githubUrl != "" {
		if err := validate.Var(githubUrl, "url"); err != nil {
			api.Error(c, http.StatusBadRequest, "githubUrl must be a valid URL", nil)
			return
		}
	}

	thumbnail := proj.Thumbnail
	var newPath string
	file, err := c.FormFile("thumbnail")
	if err == nil {
		if err := os.MkdirAll("uploads", 0o755); err != nil {
			slog.Error("error creating uploads directory", "error", err)
			api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
			return
		}
		filename := uuid.NewString() + filepath.Ext(file.Filename)
		newPath = filepath.Join("uploads", filename)
		if err := c.SaveUploadedFile(file, newPath); err != nil {
			slog.Error("error saving thumbnail", "error", err)
			api.Error(c, http.StatusInternalServerError, "error while uploading thumbnail", nil)
			return
		}
		thumbnail = "/uploads/" + filename
	}

	params := models.UpdateFeaturedProjectParams{
		Liveurl: sql.NullString{
			String: liveUrl,
			Valid:  liveUrl != "",
		},
		Githuburl: sql.NullString{
			String: githubUrl,
			Valid:  githubUrl != "",
		},
		Thumbnail:   thumbnail,
		Name:        name,
		Description: description,
		Tags:        tags,
		ID:          id,
	}
	updated, err := q.UpdateFeaturedProject(c, params)
	if err != nil {
		if newPath != "" {
			os.Remove(newPath)
		}
		slog.Error("error editing featured project", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while editing featured project", nil)
		return
	}
	if newPath != "" {
		os.Remove(filepath.Join("uploads", filepath.Base(proj.Thumbnail)))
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
