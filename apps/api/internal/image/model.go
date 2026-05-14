package image

import (
	"time"
)

// Image represents an uploaded image record.
type Image struct {
	ID           string    `json:"id"`
	UserID       string    `json:"user_id,omitempty"`
	Username     string    `json:"username"`
	Title        string    `json:"title"`
	Description  string    `json:"description,omitempty"`
	Filename     string    `json:"filename"`
	OriginalName string    `json:"original_name"`
	FilePath     string    `json:"file_path,omitempty"`
	FileSize     int64     `json:"file_size"`
	ContentType  string    `json:"content_type"`
	ViewCount    int       `json:"view_count"`
	IsPublic     bool      `json:"is_public"`
	CreatedAt    time.Time `json:"created_at"`
	URL          string    `json:"url,omitempty"`
}

// ImageDetail is the full image response with URL.
type ImageDetail struct {
	Image
	URL string `json:"url"`
}

// ListResponse is the paginated image list response.
type ListResponse struct {
	Images     []Image `json:"images"`
	Total     int64   `json:"total"`
	Page      int     `json:"page"`
	Limit     int     `json:"limit"`
	TotalPages int    `json:"total_pages"`
}

// ListRequest is the DTO for image listing.
type ListRequest struct {
	Page   int    `query:"page"`
	Limit  int    `query:"limit"`
	Sort   string `query:"sort"`
	Order  string `query:"order"`
	Search string `query:"search"`
}
