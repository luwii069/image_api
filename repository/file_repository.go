// sql queries
// Executes raw SQL queries against MySQL (INSERT, SELECT, DELETE, SUM).
package repository

import (
	"context"
	"database/sql"

	"file-service/models"
)

type FileRepository struct {
	db *sql.DB
}

func NewFileRepository(db *sql.DB) *FileRepository {
	return &FileRepository{db: db}
}

func (r *FileRepository) Save(ctx context.Context, f *models.File) error {
	query := `
		INSERT INTO files (id, shop_id, file_type, original_name, file_path, file_size, mime_type, metadata, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query,
		f.ID, f.ShopID, f.FileType, f.OriginalName, f.FilePath, f.FileSize, f.MimeType, f.Metadata, f.CreatedAt, f.UpdatedAt,
	)
	return err
}

func (r *FileRepository) GetByID(ctx context.Context, id, shopID string) (*models.File, error) {
	query := `SELECT id, shop_id, file_type, original_name, file_path, file_size, mime_type, IFNULL(metadata, '{}'), created_at, updated_at 
	          FROM files WHERE id = ? AND shop_id = ?`
	row := r.db.QueryRowContext(ctx, query, id, shopID)

	var f models.File
	err := row.Scan(&f.ID, &f.ShopID, &f.FileType, &f.OriginalName, &f.FilePath, &f.FileSize, &f.MimeType, &f.Metadata, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &f, nil
}

func (r *FileRepository) Delete(ctx context.Context, id, shopID string) error {
	query := `DELETE FROM files WHERE id = ? AND shop_id = ?`
	res, err := r.db.ExecContext(ctx, query, id, shopID)
	if err != nil {
		return err
	}
	rows, _ := res.RowsAffected()
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *FileRepository) GetShopUsage(ctx context.Context, shopID string) (*models.StorageUsageResponse, error) {
	// Calculates byte totals using JSON extraction or fallback to MB conversion
	query := `
		SELECT 
			IFNULL(SUM(CAST(JSON_UNQUOTE(JSON_EXTRACT(metadata, '$.size_bytes')) AS UNSIGNED)), 0),
			IFNULL(SUM(file_size), 0),
			COUNT(id)
		FROM files WHERE shop_id = ?`

	var totalBytes int64
	var totalMB float64
	var totalFiles int64

	err := r.db.QueryRowContext(ctx, query, shopID).Scan(&totalBytes, &totalMB, &totalFiles)
	if err != nil {
		return nil, err
	}

	if totalBytes == 0 && totalMB > 0 {
		totalBytes = int64(totalMB * 1024 * 1024)
	}

	return &models.StorageUsageResponse{
		ShopID:     shopID,
		TotalBytes: totalBytes,
		TotalMB:    totalMB,
		TotalFiles: totalFiles,
	}, nil
}