package image

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"

	"github.com/socialai/api/internal/auth"
	"github.com/socialai/api/internal/response"
)

// Handler handles HTTP requests for image operations.
type Handler struct {
	svc *Service
}

// NewHandler creates a new image handler.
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
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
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

// CheckOwnership returns the owner ID and public status of an image by filename.
func (h *Handler) CheckOwnership(ctx context.Context, filename string) (ownerID string, isPublic bool, err error) {
	return h.svc.CheckOwnership(ctx, filename)
}

// ServeFile serves a file from the upload directory.
func ServeFile(uploadDir string) echo.HandlerFunc {
	return func(c echo.Context) error {
		filename := c.Param("*")
		if filename == "" {
			return c.JSON(http.StatusBadRequest, map[string]string{"message": "filename required"})
		}
		return c.File(uploadDir + "/" + filename)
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
	case errors.Is(err, ErrFileTooLarge):
		return response.Send(c, response.BadRequest("file too large"))
	default:
		return response.Send(c, response.InternalError("internal server error"))
	}
}
