package projects

import (
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"time"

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
	return &Handler{
		cfg: cfg, db: db,
	}
}

type AddProjectRequest struct {
	ProjectName     string `json:"projectName" binding:"required,min=2,max=100"`
	ProjectYear     int    `json:"projectYear" binding:"required"`
	ProjectDate     string `json:"projectDate" binding:"required"`
	ProjectLink     string `json:"projectLink" binding:"required,url"`
	ProjectLinkText string `json:"projectLinkText"`
}

func (h Handler) AddProject(c *gin.Context) {
	var req AddProjectRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid body", errs)
		return
	}
	date, err := time.Parse(time.RFC3339, req.ProjectDate)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "projectDate must be a valid UTC date string", nil)
		return
	}
	q := models.New(h.db)
	params := models.AddProjectParams{
		ProjectName: req.ProjectName,
		ProjectYear: int32(req.ProjectYear),
		ProjectDate: date,
		ProjectLink: req.ProjectLink,
		ProjectLinkText: sql.NullString{
			String: req.ProjectLinkText,
			Valid:  req.ProjectLinkText != "",
		},
	}
	added, err := q.AddProject(c, params)
	if err != nil {
		slog.Error("error adding project", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while adding project", nil)
		return
	}
	api.Success(c, http.StatusCreated, added)
}

func (h Handler) GetProjects(c *gin.Context) {
	q := models.New(h.db)
	all, err := q.QueryProjects(c)
	if err != nil {
		slog.Error("error querying projects", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	api.Success(c, http.StatusOK, all)
}

type UpdateProjectRequest struct {
	ProjectName     *string `json:"projectName"`
	ProjectYear     *int    `json:"projectYear"`
	ProjectDate     *string `json:"projectDate"`
	ProjectLink     *string `json:"projectLink"`
	ProjectLinkText *string `json:"projectLinkText"`
}

func (h Handler) EditProject(c *gin.Context) {
	var req UpdateProjectRequest
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a project id", nil)
		return
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "invalid project id", nil)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid request body", errs)
		return
	}
	proj, err := q.QueryProject(c, parsedID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that project", nil)
			return
		}
		slog.Error("error querying project", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}

	projectName := req.ProjectName
	if projectName == nil {
		projectName = &proj.ProjectName
	}
	projectYear := req.ProjectYear
	if projectYear == nil {
		y := int(proj.ProjectYear)
		projectYear = &y
	}
	projectDate := req.ProjectDate
	if projectDate == nil {
		d := proj.ProjectDate.Format(time.RFC3339)
		projectDate = &d
	}
	projectLink := req.ProjectLink
	if projectLink == nil {
		projectLink = &proj.ProjectLink
	}
	projectLinkText := req.ProjectLinkText
	if projectLinkText == nil {
		if proj.ProjectLinkText.Valid {
			projectLinkText = &proj.ProjectLinkText.String
		} else {
			s := ""
			projectLinkText = &s
		}
	}

	full := AddProjectRequest{
		ProjectName:     *projectName,
		ProjectYear:     *projectYear,
		ProjectDate:     *projectDate,
		ProjectLink:     *projectLink,
		ProjectLinkText: *projectLinkText,
	}
	validate := validator.New()
	if err := validate.Struct(full); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid fields", errs)
		return
	}

	parsedDate, err := time.Parse(time.RFC3339, full.ProjectDate)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "projectDate must be a valid UTC date string", nil)
		return
	}

	params := models.UpdateProjectParams{
		ProjectName: full.ProjectName,
		ProjectYear: int32(full.ProjectYear),
		ProjectDate: parsedDate,
		ProjectLink: full.ProjectLink,
		ProjectLinkText: sql.NullString{
			String: full.ProjectLinkText,
			Valid:  full.ProjectLinkText != "",
		},
		ID: parsedID,
	}
	updated, err := q.UpdateProject(c, params)
	if err != nil {
		slog.Error("error editing project", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while editing project", nil)
		return
	}
	api.Success(c, http.StatusOK, updated)
}

func (h Handler) DeleteProject(c *gin.Context) {
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a project id", nil)
		return
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "invalid project id", nil)
		return
	}
	rowsAffected, err := q.DeleteProject(c, parsedID)
	if err != nil {
		slog.Error("error deleting project", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	if rowsAffected == 0 {
		api.Error(c, http.StatusNotFound, "couldn't find that project", nil)
		return
	}
	api.Success(c, http.StatusOK, nil)
}
