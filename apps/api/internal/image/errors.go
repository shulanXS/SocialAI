package image

import "errors"

var (
	ErrImageNotFound   = errors.New("image not found")
	ErrNotAuthorized   = errors.New("not authorized to perform this action")
	ErrFileTooLarge    = errors.New("file size exceeds limit")
	ErrInvalidFileType = errors.New("invalid file type")
	ErrUploadFailed    = errors.New("upload failed")
)
