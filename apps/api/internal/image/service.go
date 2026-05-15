package image

import (
	"context"
	"fmt"
	"io"
	"log"
	"math"
	"mime/multipart"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/socialai/api/internal"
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

func (s *Service) CheckOwnership(ctx context.Context, filename string) (ownerID string, isPublic bool, err error) {
	return s.Repo.GetOwnershipByFilename(ctx, filename)
}

func (s *Service) Upload(ctx context.Context, userID, username string, fileHeader *multipart.FileHeader, title, description string, isPublic bool) (*ImageDetail, error) {
	contentType := fileHeader.Header.Get("Content-Type")
	if !AllowedContentTypes[contentType] {
		return nil, ErrInvalidFileType
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("open file: %w", err)
	}
	defer src.Close()

	headerBuf := make([]byte, 12)
	n, err := src.Read(headerBuf)
	if err != nil && err != io.EOF {
		return nil, fmt.Errorf("read file header: %w", err)
	}
	if err := ValidateFileContent(headerBuf[:n], contentType); err != nil {
		return nil, fmt.Errorf("file validation: %w", err)
	}

	ext := ExtByContentType[contentType]
	storedFilename := GenerateFilename(userID, ext)

	pipeReader, pipeWriter := io.Pipe()
	var saveErr error
	go func() {
		defer pipeWriter.Close()
		if _, err := pipeWriter.Write(headerBuf[:n]); err != nil {
			saveErr = fmt.Errorf("write header to pipe: %w", err)
			return
		}
		if _, err := io.Copy(pipeWriter, src); err != nil {
			saveErr = fmt.Errorf("stream file body: %w", err)
		}
	}()

	if _, err := s.Storage.Save(pipeReader, storedFilename, fileHeader.Size); err != nil {
		return nil, fmt.Errorf("save file: %w", err)
	}
	if saveErr != nil {
		s.Storage.Delete(storedFilename)
		return nil, saveErr
	}

	img, err := s.Repo.Create(ctx, db.CreateImageParams{
		UserID:       pgtype.UUID{Bytes: uuid.MustParse(userID), Valid: true},
		Title:        title,
		Description:  toPgText(description),
		Filename:     storedFilename,
		OriginalName: fileHeader.Filename,
		FilePath:     storedFilename,
		FileSize:     fileHeader.Size,
		ContentType: contentType,
		IsPublic:     isPublic,
	})
	if err != nil {
		s.Storage.Delete(storedFilename)
		return nil, fmt.Errorf("create image record: %w", err)
	}

	return &ImageDetail{
		Image: dbRowToImage(img),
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

	if !row.IsPublic && requesterID != internal.UID(row.UserID) {
		return nil, ErrNotAuthorized
	}

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := s.Repo.IncrementViewCount(ctx, id); err != nil {
			log.Printf("failed to increment view count for %s: %v", id, err)
		}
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
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 20
	}

	search := escapeLikeWildcards(req.Search)
	var searchArg interface{}
	if search != "" {
		searchArg = search
	}

	rows, err := s.Repo.List(ctx, db.ListImagesParams{
		Search:    searchArg,
		Sortcol:   req.Sort,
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
		images = append(images, dbRowToImage(row))
	}

	for i := range images {
		images[i].URL = s.Storage.GetURL(images[i].Filename)
	}

	if req.Order == "asc" {
		for i, j := 0, len(images)-1; i < j; i, j = i+1, j-1 {
			images[i], images[j] = images[j], images[i]
		}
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
	if internal.UID(row.UserID) != requesterID {
		return ErrNotAuthorized
	}

	if err := s.Repo.Delete(ctx, id, requesterID); err != nil {
		return fmt.Errorf("delete image: %w", err)
	}

	if err := s.Storage.Delete(row.Filename); err != nil {
		log.Printf("warning: failed to delete image file %s: %v", row.Filename, err)
	}

	return nil
}

// ─── Helpers ───────────────────────────────────────────────────────────────────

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

func dbRowToImage(row any) Image {
	switch r := row.(type) {
	case *db.Image:
		return Image{
			ID:           internal.UID(r.ID),
			UserID:       internal.UID(r.UserID),
			Username:     "",
			Title:        r.Title,
			Description:  internal.DescOrEmpty(r.Description),
			Filename:     r.Filename,
			OriginalName: r.OriginalName,
			FilePath:     r.FilePath,
			FileSize:     r.FileSize,
			ContentType:  r.ContentType,
			ViewCount:    int(r.ViewCount),
			IsPublic:    r.IsPublic,
			CreatedAt:    r.CreatedAt.Time,
		}
	case *db.GetImageByIDRow:
		return Image{
			ID:           internal.UID(r.ID),
			UserID:       internal.UID(r.UserID),
			Username:     r.Username,
			Title:        r.Title,
			Description:  internal.DescOrEmpty(r.Description),
			Filename:     r.Filename,
			OriginalName: r.OriginalName,
			FilePath:     r.FilePath,
			FileSize:     r.FileSize,
			ContentType:  r.ContentType,
			ViewCount:    int(r.ViewCount),
			IsPublic:    r.IsPublic,
			CreatedAt:    r.CreatedAt.Time,
		}
	case db.ListImagesRow:
		return Image{
			ID:           internal.UID(r.ID),
			UserID:       internal.UID(r.UserID),
			Username:     r.Username,
			Title:        r.Title,
			Description:  internal.DescOrEmpty(r.Description),
			Filename:     r.Filename,
			OriginalName: r.OriginalName,
			FilePath:     r.FilePath,
			FileSize:     r.FileSize,
			ContentType:  r.ContentType,
			ViewCount:    int(r.ViewCount),
			IsPublic:    r.IsPublic,
			CreatedAt:    r.CreatedAt.Time,
		}
	}
	return Image{}
}
