package image

import (
	"context"
	"fmt"
	"io"
	"math"
	"mime/multipart"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/socialai/api/internal/repository/db"
)

type Service struct {
	Repo    *Repo
	Storage *Storage
}

func NewService(q *db.Queries, storage *Storage) *Service {
	return &Service{
		Repo:    NewRepo(q),
		Storage: storage,
	}
}

func (s *Service) Upload(ctx context.Context, userID, username string, fileHeader *multipart.FileHeader, title, description string, isPublic bool) (*ImageDetail, error) {
	contentType := fileHeader.Header.Get("Content-Type")
	if !allowedContentTypes[contentType] {
		return nil, ErrInvalidFileType
	}
	if fileHeader.Size > 10<<20 {
		return nil, ErrFileTooLarge
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer src.Close()

	data, err := io.ReadAll(src)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	if err := ValidateFileContent(data, contentType); err != nil {
		return nil, fmt.Errorf("file validation: %w", err)
	}

	storedFilename := GenerateFilename(userID, getExt(contentType))

	if _, err := s.Storage.Save(strings.NewReader(string(data)), storedFilename, int64(len(data)), contentType); err != nil {
		return nil, fmt.Errorf("save file: %w", err)
	}

	img, err := s.Repo.Create(ctx, db.CreateImageParams{
		UserID:       pgtype.UUID{Bytes: uuid.MustParse(userID), Valid: true},
		Title:        title,
		Description:  toPgText(description),
		Filename:     storedFilename,
		OriginalName: fileHeader.Filename,
		FilePath:     storedFilename,
		FileSize:     int64(len(data)),
		ContentType: contentType,
		IsPublic:     isPublic,
	})
	if err != nil {
		s.Storage.Delete(storedFilename)
		return nil, fmt.Errorf("create image record: %w", err)
	}

	return &ImageDetail{
		Image: dbImageToImage(img),
		URL:   s.Storage.GetURL(storedFilename),
	}, nil
}

func (s *Service) GetByID(ctx context.Context, id, requesterID string) (*ImageDetail, error) {
	row, err := s.Repo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get image: %w", err)
	}
	if row == nil {
		return nil, ErrImageNotFound
	}

	if !row.IsPublic && requesterID != uuid.UUID(row.UserID.Bytes).String() {
		return nil, ErrNotAuthorized
	}

	go func() {
		_ = s.Repo.IncrementViewCount(context.Background(), id)
	}()

	return &ImageDetail{
		Image: dbRowToImage(row),
		URL:   s.Storage.GetURL(row.Filename),
	}, nil
}

func (s *Service) List(ctx context.Context, req ListRequest) (*ListResponse, error) {
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 50 {
		req.Limit = 20
	}
	sortCol := "created_at"
	if req.Sort == "view_count" {
		sortCol = "view_count"
	}

	search := escapeLikeWildcards(req.Search)
	var searchArg interface{}
	if search != "" {
		searchArg = search
	}

	rows, err := s.Repo.List(ctx, db.ListImagesParams{
		Search:    searchArg,
		Sortcol:   sortCol,
		RowLimit:  int32(req.Limit),
		RowOffset: int32((req.Page - 1) * req.Limit),
	})
	if err != nil {
		return nil, fmt.Errorf("list images: %w", err)
	}

	total, err := s.Repo.Count(ctx, searchArg)
	if err != nil {
		return nil, fmt.Errorf("count images: %w", err)
	}

	images := make([]Image, 0, len(rows))
	for _, row := range rows {
		images = append(images, dbListRowToImage(row))
	}

	for i := range images {
		images[i].URL = s.Storage.GetURL(images[i].Filename)
	}

	totalPages := int(math.Ceil(float64(total) / float64(req.Limit)))
	return &ListResponse{
		Images:     images,
		Total:     total,
		Page:      req.Page,
		Limit:     req.Limit,
		TotalPages: totalPages,
	}, nil
}

func (s *Service) Delete(ctx context.Context, id, requesterID string) error {
	row, err := s.Repo.GetByID(ctx, id)
	if err != nil {
		return fmt.Errorf("get image: %w", err)
	}
	if row == nil {
		return ErrImageNotFound
	}
	if uuid.UUID(row.UserID.Bytes).String() != requesterID {
		return ErrNotAuthorized
	}

	if err := s.Repo.Delete(ctx, id, requesterID); err != nil {
		return fmt.Errorf("delete image: %w", err)
	}

	if err := s.Storage.Delete(row.Filename); err != nil {
		fmt.Printf("failed to delete file %s: %v\n", row.Filename, err)
	}

	return nil
}

// ─── Helpers ───────────────────────────────────────────────────────────────────

func getExt(contentType string) string {
	switch contentType {
	case "image/jpeg":
		return ".jpg"
	case "image/png":
		return ".png"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	}
	return ""
}

func escapeLikeWildcards(s string) string {
	s = strings.ReplaceAll(s, "\\", "\\\\")
	s = strings.ReplaceAll(s, "%", "\\%")
	s = strings.ReplaceAll(s, "_", "\\_")
	return s
}

func toPgText(s string) pgtype.Text {
	if s == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: s, Valid: true}
}

func dbImageToImage(img *db.Image) Image {
	desc := ""
	if img.Description.Valid {
		desc = img.Description.String
	}
	return Image{
		ID:           uuid.UUID(img.ID.Bytes).String(),
		UserID:       uuid.UUID(img.UserID.Bytes).String(),
		Title:        img.Title,
		Description:  desc,
		Filename:     img.Filename,
		OriginalName: img.OriginalName,
		FilePath:     img.FilePath,
		FileSize:     img.FileSize,
		ContentType:  img.ContentType,
		ViewCount:    int(img.ViewCount),
		IsPublic:    img.IsPublic,
		CreatedAt:    img.CreatedAt.Time,
	}
}

func dbRowToImage(row *db.GetImageByIDRow) Image {
	desc := ""
	if row.Description.Valid {
		desc = row.Description.String
	}
	return Image{
		ID:           uuid.UUID(row.ID.Bytes).String(),
		UserID:       uuid.UUID(row.UserID.Bytes).String(),
		Username:     row.Username,
		Title:        row.Title,
		Description:  desc,
		Filename:     row.Filename,
		OriginalName: row.OriginalName,
		FilePath:     row.FilePath,
		FileSize:     row.FileSize,
		ContentType:  row.ContentType,
		ViewCount:    int(row.ViewCount),
		IsPublic:    row.IsPublic,
		CreatedAt:    row.CreatedAt.Time,
	}
}

func dbListRowToImage(row db.ListImagesRow) Image {
	desc := ""
	if row.Description.Valid {
		desc = row.Description.String
	}
	return Image{
		ID:           uuid.UUID(row.ID.Bytes).String(),
		UserID:       uuid.UUID(row.UserID.Bytes).String(),
		Username:     row.Username,
		Title:        row.Title,
		Description:  desc,
		Filename:     row.Filename,
		OriginalName: row.OriginalName,
		FilePath:     row.FilePath,
		FileSize:     row.FileSize,
		ContentType:  row.ContentType,
		ViewCount:    int(row.ViewCount),
		IsPublic:    row.IsPublic,
		CreatedAt:    row.CreatedAt.Time,
	}
}
