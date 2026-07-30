package experience

import (
	"database/sql"
	"log/slog"
	"net/http"
	"time"

	"github.com/Taterbro/portfolio-backend/internal/api"
	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/db/models"
	"github.com/Taterbro/portfolio-backend/internal/utils"
	"github.com/gin-gonic/gin"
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
