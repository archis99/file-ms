package repository

import (
	"context"

	"github.com/archis99/file-ms/internal/model"
)

type FileRepository interface {
	Save(ctx context.Context, file *model.File) error
	GetByID(ctx context.Context, id string) (*model.File, error)
	DeleteByID(ctx context.Context, id string) error
}
