package journals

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
	return &Handler{
		cfg: cfg, db: db,
	}
}

func (h Handler) GetJournals(c *gin.Context) {
	q := models.New(h.db)
	all, err := q.QueryJournals(c)
	if err != nil {
		slog.Error("error querying journals", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	api.Success(c, http.StatusOK, all)
}

func (h Handler) AddJournal(c *gin.Context) {
	title := strings.TrimSpace(c.PostForm("title"))
	body := strings.TrimSpace(c.PostForm("body"))
	mood := c.PostForm("mood")
	tags := c.PostFormArray("tags")

	validate := validator.New()
	if err := validate.Var(title, "required,min=2,max=200"); err != nil {
		api.Error(c, http.StatusBadRequest, "title must be between 2 and 200 characters", nil)
		return
	}
	if err := validate.Var(body, "required,min=10,max=1000"); err != nil {
		api.Error(c, http.StatusBadRequest, "body must be between 10 and 1000 characters", nil)
		return
	}
	if err := validate.Var(mood, "required,max=10"); err != nil {
		api.Error(c, http.StatusBadRequest, "mood is required and must be at most 10 characters", nil)
		return
	}

	var media []string
	var path string
	file, err := c.FormFile("media")
	if err == nil {
		if err := os.MkdirAll("uploads", 0o755); err != nil {
			slog.Error("error creating uploads directory", "error", err)
			api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
			return
		}
		filename := uuid.NewString() + filepath.Ext(file.Filename)
		path = filepath.Join("uploads", filename)
		if err := c.SaveUploadedFile(file, path); err != nil {
			slog.Error("error saving media", "error", err)
			api.Error(c, http.StatusInternalServerError, "error while uploading media", nil)
			return
		}
		media = []string{"/uploads/" + filename}
	}

	q := models.New(h.db)
	params := models.AddJournalParams{
		Title: title,
		Media: media,
		Body:  body,
		Tags:  tags,
		Mood:  mood,
	}
	added, err := q.AddJournal(c, params)
	if err != nil {
		if path != "" {
			os.Remove(path)
		}
		slog.Error("error adding journal", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while adding journal", nil)
		return
	}
	api.Success(c, http.StatusCreated, added)
}

func (h Handler) EditJournal(c *gin.Context) {
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a journal id", nil)
		return
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "invalid journal id", nil)
		return
	}
	journal, err := q.QueryJournal(c, parsedID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that journal", nil)
			return
		}
		slog.Error("error querying journal", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}

	title := strings.TrimSpace(c.PostForm("title"))
	if title == "" {
		title = journal.Title
	}
	body := strings.TrimSpace(c.PostForm("body"))
	if body == "" {
		body = journal.Body
	}
	mood := c.PostForm("mood")
	if mood == "" {
		mood = journal.Mood
	}
	tags := c.PostFormArray("tags")
	if len(tags) == 0 {
		tags = journal.Tags
	}

	validate := validator.New()
	if err := validate.Var(title, "required,min=2,max=200"); err != nil {
		api.Error(c, http.StatusBadRequest, "title must be between 2 and 200 characters", nil)
		return
	}
	if err := validate.Var(body, "required,min=10,max=1000"); err != nil {
		api.Error(c, http.StatusBadRequest, "body must be between 10 and 1000 characters", nil)
		return
	}
	if err := validate.Var(mood, "required,max=10"); err != nil {
		api.Error(c, http.StatusBadRequest, "mood must be at most 10 characters", nil)
		return
	}

	media := journal.Media
	var newPath string
	file, err := c.FormFile("media")
	if err == nil {
		if err := os.MkdirAll("uploads", 0o755); err != nil {
			slog.Error("error creating uploads directory", "error", err)
			api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
			return
		}
		filename := uuid.NewString() + filepath.Ext(file.Filename)
		newPath = filepath.Join("uploads", filename)
		if err := c.SaveUploadedFile(file, newPath); err != nil {
			slog.Error("error saving media", "error", err)
			api.Error(c, http.StatusInternalServerError, "error while uploading media", nil)
			return
		}
		media = []string{"/uploads/" + filename}
	}

	params := models.UpdateJournalParams{
		Title: title,
		Media: media,
		Body:  body,
		Tags:  tags,
		Mood:  mood,
		ID:    parsedID,
	}
	updated, err := q.UpdateJournal(c, params)
	if err != nil {
		if newPath != "" {
			os.Remove(newPath)
		}
		slog.Error("error editing journal", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while editing journal", nil)
		return
	}
	if newPath != "" && len(journal.Media) > 0 {
		os.Remove(filepath.Join("uploads", filepath.Base(journal.Media[0])))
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
		api.Error(c, http.StatusBadRequest, "please enter a journal id", nil)
		return
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "invalid journal id", nil)
		return
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		errs := utils.FormatValidationErrors(err)
		api.Error(c, http.StatusBadRequest, "invalid request body", errs)
		return
	}
	if _, err := q.QueryJournal(c, parsedID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that journal", nil)
			return
		}
		slog.Error("error querying journal", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	params := models.ResetJournalTagsParams{
		Tags: req.Tags,
		ID:   parsedID,
	}
	if err := q.ResetJournalTags(c, params); err != nil {
		slog.Error("error resetting tags", "error", err)
		api.Error(c, http.StatusInternalServerError, "error while editing journal", nil)
		return
	}
	api.Success(c, http.StatusOK, nil)
}

func (h Handler) DeleteJournal(c *gin.Context) {
	q := models.New(h.db)
	id, ok := c.Params.Get("id")
	if !ok {
		api.Error(c, http.StatusBadRequest, "please enter a journal id", nil)
		return
	}
	parsedID, err := uuid.Parse(id)
	if err != nil {
		api.Error(c, http.StatusBadRequest, "invalid journal id", nil)
		return
	}
	journal, err := q.QueryJournal(c, parsedID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			api.Error(c, http.StatusNotFound, "couldn't find that journal", nil)
			return
		}
		slog.Error("error querying journal", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	rowsAffected, err := q.DeleteJournal(c, parsedID)
	if err != nil {
		slog.Error("error deleting journal", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong on our end", nil)
		return
	}
	if rowsAffected == 0 {
		api.Error(c, http.StatusNotFound, "couldn't find that journal", nil)
		return
	}
	if len(journal.Media) > 0 {
		os.Remove(filepath.Join("uploads", filepath.Base(journal.Media[0])))
	}
	api.Success(c, http.StatusOK, nil)
}
