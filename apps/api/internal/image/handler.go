package image

import (
	"context"
	"errors"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/labstack/echo/v4"

	"github.com/socialai/api/internal/auth"
	"github.com/socialai/api/internal/response"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

func (h *Handler) Upload(c echo.Context) error {
	userID := auth.GetUserID(c)
	if userID == "" {
		return response.Send(c, response.Unauthorized("authentication required"))
	}
	username := auth.GetUsername(c)

	title := c.FormValue("title")
	if title == "" {
		return response.Send(c, response.BadRequest("title is required"))
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		return response.Send(c, response.BadRequest("file is required"))
	}

	isPublic := c.FormValue("is_public") == "true"
	description := c.FormValue("description")

	result, err := h.svc.Upload(
		c.Request().Context(),
		userID,
		username,
		fileHeader,
		title,
		description,
		isPublic,
	)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Send(c, response.Created(result))
}

func (h *Handler) List(c echo.Context) error {
	page, err := strconv.Atoi(c.QueryParam("page"))
	if err != nil || page < 1 {
		page = 1
	}
	limit, err := strconv.Atoi(c.QueryParam("limit"))
	if err != nil || limit < 1 || limit > 100 {
		limit = 20
	}
	sort := c.QueryParam("sort")
	order := c.QueryParam("order")
	search := c.QueryParam("search")

	result, err := h.svc.List(c.Request().Context(), ListRequest{
		Page:   page,
		Limit:  limit,
		Sort:   sort,
		Order:  order,
		Search: search,
	})
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Send(c, response.OK(result))
}

func (h *Handler) GetByID(c echo.Context) error {
	id := c.Param("id")
	requesterID := auth.GetUserID(c)

	result, err := h.svc.GetByID(c.Request().Context(), id, requesterID)
	if err != nil {
		return h.mapError(c, err)
	}

	return response.Send(c, response.OK(result))
}

func (h *Handler) Delete(c echo.Context) error {
	userID := auth.GetUserID(c)
	if userID == "" {
		return response.Send(c, response.Unauthorized("authentication required"))
	}

	id := c.Param("id")
	if err := h.svc.Delete(c.Request().Context(), id, userID); err != nil {
		return h.mapError(c, err)
	}

	return response.Send(c, response.OK(map[string]string{"message": "image deleted"}))
}

func (h *Handler) CheckOwnership(ctx context.Context, filename string) (ownerID string, isPublic bool, err error) {
	return h.svc.CheckOwnership(ctx, filename)
}

func ServeFile(uploadDir string) echo.HandlerFunc {
	return func(c echo.Context) error {
		filename := c.Param("*")
		if filename == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": "filename required"})
		}
		clean := filepath.Clean(filepath.Base(filename))
		if clean == "" || strings.HasPrefix(clean, ".") || strings.Contains(filename, "..") {
			return c.JSON(http.StatusForbidden, map[string]string{"message": "access denied"})
		}
		return c.File(uploadDir + "/" + clean)
	}
}

func (h *Handler) mapError(c echo.Context, err error) error {
	switch {
	case errors.Is(err, ErrImageNotFound):
		return response.Send(c, response.NotFound("image not found"))
	case errors.Is(err, ErrNotAuthorized):
		return response.Send(c, response.Forbidden("not authorized to access this image"))
	case errors.Is(err, ErrInvalidFileType):
		return response.Send(c, response.BadRequest("invalid file type"))
	default:
		return response.Send(c, response.InternalError("internal server error"))
	}
}
