// Package internal provides shared helpers used across multiple packages.
package internal

import (
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

// UID converts a pgtype.UUID to its string representation.
func UID(id pgtype.UUID) string {
	return uuid.UUID(id.Bytes).String()
}

// DescOrEmpty converts a pgtype.Text to a plain string.
func DescOrEmpty(t pgtype.Text) string {
	if t.Valid {
		return t.String
	}
	return ""
}
