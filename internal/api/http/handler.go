package http

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/example/url-shortener-simple/internal/domain"
	"github.com/gin-gonic/gin"
)

type LinkService interface {
	Shorten(ctx context.Context, originalURL string, customCode string) (*domain.Link, error)
	Resolve(ctx context.Context, shortCode string) (string, error)
}

type Handler struct {
	service LinkService
	baseURL string
	log     *slog.Logger
}

func NewHandler(service LinkService, baseURL string, log *slog.Logger) *Handler {
	return &Handler{service: service, baseURL: strings.TrimRight(baseURL, "/"), log: log}
}

func (h *Handler) RegisterRoutes(router *gin.Engine) {
	router.GET("/health", h.Health)
	router.POST("/api/links", h.Shorten)
	router.GET("/s/:short_code", h.Redirect)
}

func (h *Handler) Health(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func (h *Handler) Shorten(c *gin.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body: url is required"})
		return
	}

	link, err := h.service.Shorten(c.Request.Context(), req.URL, req.CustomCode)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.JSON(http.StatusCreated, ShortenResponse{
		ShortCode:   link.ShortCode,
		ShortURL:    h.baseURL + "/s/" + link.ShortCode,
		OriginalURL: link.OriginalURL,
		CreatedAt:   link.CreatedAt,
	})
}

func (h *Handler) Redirect(c *gin.Context) {
	shortCode := c.Param("short_code")

	originalURL, err := h.service.Resolve(c.Request.Context(), shortCode)
	if err != nil {
		h.writeError(c, err)
		return
	}

	c.Redirect(http.StatusFound, originalURL)
}

func (h *Handler) writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrLinkNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "link not found"})
	case errors.Is(err, domain.ErrShortCodeExists):
		c.JSON(http.StatusConflict, ErrorResponse{Error: "short code already exists"})
	case errors.Is(err, domain.ErrInvalidURL):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid URL: use a valid http/https URL"})
	case errors.Is(err, domain.ErrShortCodeTooLong), errors.Is(err, domain.ErrShortCodeInvalid):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	default:
		h.log.Error("internal error", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
	}
}
