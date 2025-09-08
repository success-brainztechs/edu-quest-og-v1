package domain

type UploadFile struct {
	FileName string
	MimeType string
	Prefix   string
}

type UploadFileResponse struct {
	URL string `json:"url"`
	Key string `json:"key"`
}
