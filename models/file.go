// database structure
// Provides shared data schemas and type definitions used by all layers.
package models

import "time"

type FileCategory string

const (
	CategoryPicture  FileCategory = "image"
	CategoryVideo    FileCategory = "video"
	CategoryDocument FileCategory = "document"
)

type File struct {
	ID           string       `json:"id" db:"id"`
	ShopID       string       `json:"shop_id" db:"shop_id"`
	FileType     FileCategory `json:"file_type" db:"file_type"`
	OriginalName string       `json:"original_name" db:"original_name"`
	FilePath     string       `json:"file_path" db:"file_path"`
	FileSize     float64      `json:"file_size" db:"file_size"`
	MimeType     string       `json:"mime_type" db:"mime_type"`
	Metadata     string       `json:"metadata" db:"metadata"` // Raw JSON string
	CreatedAt    time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at" db:"updated_at"`
}

type FileMetadata struct {
	StorageKey string `json:"storage_key"`
	SizeBytes  int64  `json:"size_bytes"`
	Extension  string `json:"extension"`
}

type StorageUsageResponse struct {
	ShopID     string  `json:"shop_id"`
	TotalBytes int64   `json:"total_bytes"`
	TotalMB    float64 `json:"total_mb"`
	TotalFiles int64   `json:"total_files"`
}