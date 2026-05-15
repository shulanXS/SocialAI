package image

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/google/uuid"

	"github.com/socialai/api/internal"
	"github.com/socialai/api/internal/repository/db"
)

type Repo struct {
	Q *db.Queries
}

func NewRepo(q *db.Queries) *Repo {
	return &Repo{Q: q}
}

func (r *Repo) Create(ctx context.Context, params db.CreateImageParams) (*db.Image, error) {
	img, err := r.Q.CreateImage(ctx, params)
	if err != nil {
		return nil, err
	}
	return &img, nil
}

func (r *Repo) GetByID(ctx context.Context, id string) (*db.GetImageByIDRow, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, fmt.Errorf("invalid image UUID: %w", err)
	}
	row, err := r.Q.GetImageByID(ctx, pgtype.UUID{Bytes: uid, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}

func (r *Repo) List(ctx context.Context, params db.ListImagesParams) ([]db.ListImagesRow, error) {
	return r.Q.ListImages(ctx, params)
}

func (r *Repo) Count(ctx context.Context, search interface{}) (int64, error) {
	return r.Q.CountImages(ctx, search)
}

func (r *Repo) IncrementViewCount(ctx context.Context, id string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	return r.Q.IncrementViewCount(ctx, pgtype.UUID{Bytes: uid, Valid: true})
}

func (r *Repo) GetOwnershipByFilename(ctx context.Context, filename string) (ownerID string, isPublic bool, err error) {
	row, err := r.Q.GetImageOwnershipByFilename(ctx, filename)
	if err != nil {
		return "", false, err
	}
	return internal.UID(row.UserID), row.IsPublic, nil
}

func (r *Repo) Delete(ctx context.Context, id, userID string) error {
	uid, err := uuid.Parse(id)
	if err != nil {
		return err
	}
	uid2, err := uuid.Parse(userID)
	if err != nil {
		return err
	}
	return r.Q.DeleteImageByID(ctx, db.DeleteImageByIDParams{
		ID:     pgtype.UUID{Bytes: uid, Valid: true},
		UserID: pgtype.UUID{Bytes: uid2, Valid: true},
	})
}
