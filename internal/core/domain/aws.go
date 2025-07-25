package domain

import "github.com/google/uuid"

type UploadFile struct {
	FileName   string
	MimeType   string
	UserId     uuid.UUID
	FolderType string
}

type UploadFileResponse struct {
	URL string
	Key string
}
