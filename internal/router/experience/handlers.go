package experience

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
)

type Handler struct {
	cfg *config.Config
	db  *sql.DB
}

func NewHandler(cfg *config.Config, db *sql.DB) *Handler {
	return &Handler{cfg: cfg, db: db}
}

func (h Handler) GetExperience(c *gin.Context) {
	q := models.New(h.db)
	all, err := q.QueryExperiences(c)
	if err != nil {
		slog.Error("error querying experiences", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	api.Success(c, http.StatusOK, all)
}

type CreateExperienceRequest struct {
	Date           string   `json:"date" binding:"required"`
	FrontendDate   string   `json:"frontendDate" binding:"required"`
	CompanyName    string   `json:"companyName" binding:"required,min=2,max=100"`
	Role           string   `json:"role" binding:"required,min=2,max=50"`
	Tags           []string `json:"tags"`
	Description    string   `json:"description" binding:"required,min=10"`
	CompanyWebsite string   `json:"companyWebsite" binding:"omitempty,url"`
}

func (h Handler) AddExperience(c *gin.Context) {
	var req CreateExperienceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid body", errs)
		return
	}
	q := models.New(h.db)
	date, err := time.Parse(time.RFC3339, req.Date)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "date must be a valid UTC date string", nil)
		return
	}
	params := models.AddWorkExperienceParams{
		Date:         date,
		Frontenddate: req.FrontendDate,
		Companyname:  req.CompanyName,
		Role:         req.Role,
		Tags:         req.Tags,
		Description:  req.Description,
		Companywebsite: sql.NullString{
			String: req.CompanyWebsite,
			Valid:  req.CompanyWebsite != "",
		},
	}
	added, err := q.AddWorkExperience(c, params)
	if err != nil {
		slog.Error("error adding experience", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while adding work experience", nil)
	}
	api.Success(c, http.StatusCreated, added)

}

// TODO: test this handler, idk if it works fr
func (h Handler) GetSingleExperience(c *gin.Context) {
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter an experience id", nil)
		return
	}
	exp, err := q.QueryExperience(c, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that one", nil)
			return
		}
		slog.Error("error querying experience", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	api.Success(c, http.StatusOK, exp)
}

type replaceTagsRequest struct {
	Tags []string `json:"tags"`
}

func (h Handler) ReplaceTags(c *gin.Context) {
	var req replaceTagsRequest
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter an experience id", nil)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid request body", errs)
		return
	}
	if _, err := q.QueryExperience(c, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that experience", nil)
			return
		}
		slog.Error("error querying experience", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	params := models.ResetExperienceTagsParams{
		Tags: req.Tags,
		ID:   id,
	}
	if err := q.ResetExperienceTags(c, params); err != nil {
		slog.Error("error editing tags", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while editing work experience", nil)
		return
	}
	api.Success(c, http.StatusOK, nil)

}

func (h Handler) DeleteSingleTag(c *gin.Context) {
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter an experience id", nil)
		return
	}
	tag, ok := c.Params.Get("tag")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a tag", nil)
		return
	}
	exp, err := q.QueryExperience(c, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that experience", nil)
			return
		}
		slog.Error("error querying experience", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	newTags := make([]string, 0, len(exp.Tags))
	removed := false
	for _, t := range exp.Tags {
		if t == tag {
			removed = true
			continue
		}
		newTags = append(newTags, t)
	}
	if !removed {
		api.Error(c, http.StatusNotFound, "that tag doesn't exist on this experience", nil)
		return
	}
	params := models.ResetExperienceTagsParams{
		Tags: newTags,
		ID:   id,
	}
	if err := q.ResetExperienceTags(c, params); err != nil {
		slog.Error("error deleting tag", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	api.Success(c, http.StatusOK, newTags)
}

type UpdateExperienceRequest struct {
	Date           *string   `json:"date"`
	FrontendDate   *string   `json:"frontendDate"`
	CompanyName    *string   `json:"companyName"`
	Role           *string   `json:"role"`
	Tags           *[]string `json:"tags"`
	Description    *string   `json:"description"`
	CompanyWebsite *string   `json:"companyWebsite"`
}

func (h Handler) EditExperience(c *gin.Context) {
	var req UpdateExperienceRequest
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter an experience id", nil)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid request body", errs)
		return
	}
	exp, err := q.QueryExperience(c, id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that experience", nil)
			return
		}
		slog.Error("error querying experience", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}

	date := req.Date
	if date == nil {
		d := exp.Date.Format(time.RFC3339)
		date = &d
	}
	frontendDate := req.FrontendDate
	if frontendDate == nil {
		frontendDate = &exp.Frontenddate
	}
	companyName := req.CompanyName
	if companyName == nil {
		companyName = &exp.Companyname
	}
	role := req.Role
	if role == nil {
		role = &exp.Role
	}
	tags := req.Tags
	if tags == nil {
		tags = &exp.Tags
	}
	description := req.Description
	if description == nil {
		description = &exp.Description
	}
	companyWebsite := req.CompanyWebsite
	if companyWebsite == nil {
		if exp.Companywebsite.Valid {
			companyWebsite = &exp.Companywebsite.String
		} else {
			s := ""
			companyWebsite = &s
		}
	}

	full := CreateExperienceRequest{
		Date:           *date,
		FrontendDate:   *frontendDate,
		CompanyName:    *companyName,
		Role:           *role,
		Tags:           *tags,
		Description:    *description,
		CompanyWebsite: *companyWebsite,
	}
	validate := validator.New()
	if err := validate.Struct(full); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid fields", errs)
		return
	}

	parsedDate, err := time.Parse(time.RFC3339, full.Date)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "date must be a valid UTC date string", nil)
		return
	}

	params := models.UpdateExperienceParams{
		Date:         parsedDate,
		Frontenddate: full.FrontendDate,
		Companyname:  full.CompanyName,
		Role:         full.Role,
		Tags:         full.Tags,
		Description:  full.Description,
		Companywebsite: sql.NullString{
			String: full.CompanyWebsite,
			Valid:  full.CompanyWebsite != "",
		},
		ID: id,
	}
	updated, err := q.UpdateExperience(c, params)
	if err != nil {
		slog.Error("error editing experience", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while editing work experience", nil)
		return
	}
	api.Success(c, http.StatusOK, updated)
}
