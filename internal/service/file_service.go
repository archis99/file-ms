package service

import (
	"context"
	"fmt"
	"mime/multipart"
	"time"

	"github.com/google/uuid"

	"github.com/archis99/file-ms/internal/model"
	"github.com/archis99/file-ms/internal/repository"
	"github.com/archis99/file-ms/internal/storage"
)

type FileService interface {
	Upload(ctx context.Context, file multipart.File, header *multipart.FileHeader) (*model.File, error)
	Get(ctx context.Context, id string) (*model.File, error)
	Delete(ctx context.Context, id string) error
}

type fileService struct {
	repo    repository.FileRepository
	storage storage.ObjectStorage
}

// Constructor
func NewFileService(
	repo repository.FileRepository,
	storage storage.ObjectStorage,
) *fileService {
	return &fileService{
		repo:    repo,
		storage: storage,
	}
}

func (s *fileService) Upload(
	ctx context.Context,
	file multipart.File,
	header *multipart.FileHeader,
) (*model.File, error) {

	id := uuid.New().String()
	storageKey := fmt.Sprintf("files/%s-%s", id, header.Filename)

	// Upload to object storage
	if err := s.storage.Upload(ctx, storageKey, file); err != nil {
		return nil, err
	}

	meta := &model.File{
		ID:         id,
		Filename:   header.Filename,
		Size:       header.Size,
		StorageKey: storageKey,
		CreatedAt:  time.Now().UTC(),
	}

	// Persist metadata
	if err := s.repo.Save(ctx, meta); err != nil {
		return nil, err
	}

	return meta, nil
}

func (s *fileService) Get(ctx context.Context, id string) (*model.File, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *fileService) Delete(ctx context.Context, id string) error {
	file, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	// Delete from storage first
	if err := s.storage.Delete(ctx, file.StorageKey); err != nil {
		return err
	}

	// Then delete metadata
	return s.repo.DeleteByID(ctx, id)
}
