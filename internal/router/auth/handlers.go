package auth

import (
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/Taterbro/portfolio-backend/internal/api"
	"github.com/Taterbro/portfolio-backend/internal/config"
	"github.com/Taterbro/portfolio-backend/internal/db/models"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"golang.org/x/oauth2"
)

type Handler struct {
	cfg *config.Config
	db  *sql.DB
}

func NewHandler(cfg *config.Config, db *sql.DB) *Handler {
	return &Handler{
		cfg: cfg,
		db:  db,
	}
}

var loginState string

func (h Handler) Login(c *gin.Context) {
	loginState = uuid.New().String()
	authURL := conf.AuthCodeURL(loginState,
		oauth2.AccessTypeOffline,
		oauth2.ApprovalForce,
	)
	api.Success(c, http.StatusOK, map[string]string{"url": authURL, "message": "open the url in your browser"})
}

var userInfo struct {
	ID            string `json:"id"`
	Email         string `json:"email"`
	VerifiedEmail bool   `json:"verified_email"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func (h Handler) GoogleCallback(c *gin.Context) {
	if c.Query("state") != loginState {
		slog.Error("state mismatch deets: ", "server_state", loginState, "request_state", c.Query("state"))
		api.Error(c, http.StatusBadRequest, "state mismatch", nil)
		return
	}
	code := c.Query("code")
	tok, err := conf.Exchange(c, code)
	if err != nil {
		slog.Error("error while doing 'tok' thing", "error", err)
		api.Error(c, http.StatusInternalServerError, "something went wrong", nil)
		return
	}
	client := conf.Client(c, tok)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		slog.Error("error while doing 'resp' thing", "error", err)
		api.Error(c, http.StatusBadGateway, "something's up with google, mate, idk", nil)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		slog.Error("error while doing 'resp.StatusCode' thing", "error", err)
		api.Error(c, http.StatusBadGateway, "google returned non-200", nil)
		return
	}
	if err := json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		slog.Error("error while doing 'json.decode' thing", "error", err)
		api.Error(c, http.StatusInternalServerError, "failed to parse google response", nil)
		return
	}

	q := models.New(h.db)
	_, err = q.QueryUser(c, userInfo.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			slog.Info("error trying to find user", "user", userInfo.Email)
			api.Error(c, http.StatusNotFound, "unauthorized", nil)
			return
		} else {
			slog.Info("db query error", "err", err)
			api.Error(c, http.StatusInternalServerError, "something went wrong", nil)
			return
		}

	}
	accessToken, err := GenerateJWTToken()
	if err != nil {
		slog.Error("error generating token", "error", err)
		api.Error(c, http.StatusInternalServerError, "Error while generating token", nil)
		return
	}
	api.Success(c, http.StatusOK, map[string]string{"token": accessToken})

}
