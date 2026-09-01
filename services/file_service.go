package services

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"time"

	"github.com/chai2010/webp"
	"github.com/google/uuid"
	"golang.org/x/image/draw"

	"file-service/models"
	"file-service/repository"
)

const (
	MaxPictureDocSize = 2 * 1024 * 1024  // 2MB limit
	MaxVideoSize      = 20 * 1024 * 1024 // 20MB limit
	ResizeThreshold   = 1 * 1024 * 1024  // 1MB resize boundary
)

type FileService struct {
	repo *repository.FileRepository
	r2   *R2Service
}

func NewFileService(repo *repository.FileRepository, r2 *R2Service) *FileService {
	return &FileService{repo: repo, r2: r2}
}

func (s *FileService) ProcessAndUpload(ctx context.Context, shopID string, fileHeader *multipart.FileHeader) (*models.File, error) {
	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	category, mimeType, err := s.categorizeAndValidate(ext, fileHeader.Size)
	if err != nil {
		return nil, err
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	fileBytes, err := io.ReadAll(src)
	if err != nil {
		return nil, err
	}

	uniqueID := uuid.New().String()
	storageKey := uniqueID + ext

	if category == models.CategoryPicture {
		processedBytes, err := s.compressAndConvertToWebP(fileBytes)
		if err == nil {
			fileBytes = processedBytes
			mimeType = "image/webp"
			storageKey = uniqueID + ".webp"
		}
	}

	publicURL, err := s.r2.UploadFile(ctx, storageKey, fileBytes, mimeType)
	if err != nil {
		return nil, err
	}

	meta := models.FileMetadata{
		StorageKey: storageKey,
		SizeBytes:  int64(len(fileBytes)),
		Extension:  filepath.Ext(storageKey),
	}
	metaJSON, _ := json.Marshal(meta)

	now := time.Now().UTC()
	record := &models.File{
		ID:           uniqueID,
		ShopID:       shopID,
		FileType:     category,
		OriginalName: fileHeader.Filename,
		FilePath:     publicURL,
		FileSize:     float64(len(fileBytes)) / (1024 * 1024),
		MimeType:     mimeType,
		Metadata:     string(metaJSON),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.repo.Save(ctx, record); err != nil {
		_ = s.r2.DeleteFile(ctx, storageKey) // Rollback upload
		return nil, err
	}

	return record, nil
}

func (s *FileService) Delete(ctx context.Context, id, shopID string) error {
	record, err := s.repo.GetByID(ctx, id, shopID)
	if err != nil {
		return err
	}

	var meta models.FileMetadata
	_ = json.Unmarshal([]byte(record.Metadata), &meta)

	keyToDelete := meta.StorageKey
	if keyToDelete == "" {
		keyToDelete = filepath.Base(record.FilePath)
	}

	if err := s.r2.DeleteFile(ctx, keyToDelete); err != nil {
		return fmt.Errorf("failed to delete from R2: %w", err)
	}

	return s.repo.Delete(ctx, id, shopID)
}

func (s *FileService) GetUsage(ctx context.Context, shopID string) (*models.StorageUsageResponse, error) {
	return s.repo.GetShopUsage(ctx, shopID)
}

func (s *FileService) categorizeAndValidate(ext string, size int64) (models.FileCategory, string, error) {
	switch ext {
	case ".jpg", ".jpeg":
		if size > MaxPictureDocSize {
			return "", "", errors.New("picture exceeds 2MB limit")
		}
		return models.CategoryPicture, "image/jpeg", nil
	case ".png":
		if size > MaxPictureDocSize {
			return "", "", errors.New("picture exceeds 2MB limit")
		}
		return models.CategoryPicture, "image/png", nil
	case ".webp":
		if size > MaxPictureDocSize {
			return "", "", errors.New("picture exceeds 2MB limit")
		}
		return models.CategoryPicture, "image/webp", nil
	case ".pdf":
		if size > MaxPictureDocSize {
			return "", "", errors.New("document exceeds 2MB limit")
		}
		return models.CategoryDocument, "application/pdf", nil
	case ".doc", ".docx":
		if size > MaxPictureDocSize {
			return "", "", errors.New("document exceeds 2MB limit")
		}
		return models.CategoryDocument, "application/msword", nil
	case ".mp4":
		if size > MaxVideoSize {
			return "", "", errors.New("video exceeds 20MB limit")
		}
		return models.CategoryVideo, "video/mp4", nil
	case ".mkv":
		if size > MaxVideoSize {
			return "", "", errors.New("video exceeds 20MB limit")
		}
		return models.CategoryVideo, "video/x-matroska", nil
	default:
		return "", "", errors.New("unsupported file extension")
	}
}

func (s *FileService) compressAndConvertToWebP(data []byte) ([]byte, error) {
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	if len(data) > ResizeThreshold {
		bounds := img.Bounds()
		newWidth := bounds.Dx() / 2
		newHeight := bounds.Dy() / 2
		if newWidth > 0 && newHeight > 0 {
			dst := image.NewRGBA(image.Rect(0, 0, newWidth, newHeight))
			draw.BiLinear.Scale(dst, dst.Bounds(), img, bounds, draw.Over, nil)
			img = dst
		}
	}

	var buf bytes.Buffer
	options := &webp.Options{Lossless: false, Quality: 80}
	if err := webp.Encode(&buf, img, options); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}