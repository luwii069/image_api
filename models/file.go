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
	ID            string       `json:"id" db:"id"`
	ShopID        string       `json:"shop_id" db:"shop_id"`
	FileType      FileCategory `json:"file_type" db:"file_type"`
	OriginalName  string       `json:"original_name" db:"original_name"`
	FilePath      string       `json:"file_path" db:"file_path"`
	StorageKey    string       `json:"storage_key" db:"storage_key"` // R2 internal object key
	FileSizeMB    float64      `json:"file_size" db:"file_size"`
	FileSizeBytes int64        `json:"file_size_bytes" db:"file_size_bytes"`
	CreatedAt     time.Time    `json:"created_at" db:"created_at"`
}

type StorageUsageResponse struct {
	ShopID       string  `json:"shop_id"`
	TotalBytes   int64   `json:"total_bytes"`
	TotalMB      float64 `json:"total_mb"`
	TotalFiles   int64   `json:"total_files"`
}