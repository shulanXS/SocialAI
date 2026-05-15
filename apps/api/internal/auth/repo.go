package auth

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/socialai/api/internal/repository/db"
)

type Repo struct {
	Q *db.Queries
}

func NewRepo(q *db.Queries) *Repo {
	return &Repo{Q: q}
}

func (r *Repo) CreateUser(ctx context.Context, username, email, passwordHash string) (*db.User, error) {
	row, err := r.Q.CreateUser(ctx, db.CreateUserParams{
		Username:     username,
		Email:        email,
		PasswordHash: passwordHash,
	})
	if err != nil {
		return nil, err
	}
	return &db.User{
		ID:           row.ID,
		Username:     row.Username,
		Email:        row.Email,
		PasswordHash: passwordHash,
		CreatedAt:    row.CreatedAt,
	}, nil
}

func (r *Repo) GetUserByEmail(ctx context.Context, email string) (*db.User, error) {
	user, err := r.Q.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *Repo) GetUserByUsername(ctx context.Context, username string) (*db.User, error) {
	user, err := r.Q.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *Repo) GetUserByID(ctx context.Context, id string) (*db.GetUserByIDRow, error) {
	uid, err := uuid.Parse(id)
	if err != nil {
		return nil, nil
	}
	row, err := r.Q.GetUserByID(ctx, pgtype.UUID{Bytes: uid, Valid: true})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &row, nil
}
