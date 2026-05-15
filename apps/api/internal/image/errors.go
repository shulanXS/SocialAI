package image

import "errors"

var (
	ErrImageNotFound   = errors.New("image not found")
	ErrNotAuthorized   = errors.New("not authorized to perform this action")
	ErrInvalidFileType = errors.New("invalid file type")
)
