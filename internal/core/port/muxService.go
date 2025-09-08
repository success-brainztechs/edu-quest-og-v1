package port

import (
	"context"

	"github.com/brainztechs/edu-quest/internal/core/domain"
)

type MuxService interface {
	CreateUploadURL(ctx context.Context) (*domain.UploadURL, error)
	HandleWebhook(ctx context.Context, payload []byte) error
}
