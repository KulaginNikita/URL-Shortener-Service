package http

import (
	"context"
	"errors"
	"net/http"

	"github.com/wb-go/wbf/ginext"
	"github.com/wb-go/wbf/logger"

	"github.com/KulaginNikita/url-shortener/internal/domain"
)

type LinkService interface {
	Shorten(ctx context.Context, originalURL, customCode string) (*domain.Link, error)
	Resolve(ctx context.Context, shortCode, userAgent, ip string) (string, error)
	GetAnalytics(ctx context.Context, shortCode string) (*domain.Analytics, error)
}

type Handler struct {
	service LinkService
	logger  logger.Logger
	baseURL string
}

func NewHandler(service LinkService, log logger.Logger, baseURL string) *Handler {
	return &Handler{
		service: service,
		logger:  log,
		baseURL: baseURL,
	}
}

func (h *Handler) Shorten(c *ginext.Context) {
	var req ShortenRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid request body: url is required"})
		return
	}

	link, err := h.service.Shorten(c.Request.Context(), req.URL, req.CustomCode)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, toShortenResponse(link, h.baseURL))
}

func (h *Handler) Redirect(c *ginext.Context) {
	shortCode := c.Param("short_url")
	userAgent := c.Request.UserAgent()
	ip := c.ClientIP()

	originalURL, err := h.service.Resolve(c.Request.Context(), shortCode, userAgent, ip)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.Redirect(http.StatusFound, originalURL)
}

func (h *Handler) Analytics(c *ginext.Context) {
	shortCode := c.Param("short_url")

	analytics, err := h.service.GetAnalytics(c.Request.Context(), shortCode)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(http.StatusOK, toAnalyticsResponse(analytics))
}

func (h *Handler) handleError(c *ginext.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrLinkNotFound):
		c.JSON(http.StatusNotFound, ErrorResponse{Error: "link not found"})
	case errors.Is(err, domain.ErrShortCodeExists):
		c.JSON(http.StatusConflict, ErrorResponse{Error: "short code already exists"})
	case errors.Is(err, domain.ErrInvalidURL):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: "invalid URL: must be a valid http/https URL"})
	case errors.Is(err, domain.ErrShortCodeTooLong):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	case errors.Is(err, domain.ErrShortCodeInvalid):
		c.JSON(http.StatusBadRequest, ErrorResponse{Error: err.Error()})
	default:
		h.logger.Error("internal error", "error", err)
		c.JSON(http.StatusInternalServerError, ErrorResponse{Error: "internal server error"})
	}
}
