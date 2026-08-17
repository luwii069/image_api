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
		INSERT INTO files (id, shop_id, file_type, original_name, file_path, storage_key, file_size, file_size_bytes, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	_, err := r.db.ExecContext(ctx, query,
		f.ID, f.ShopID, f.FileType, f.OriginalName, f.FilePath, f.StorageKey, f.FileSizeMB, f.FileSizeBytes, f.CreatedAt,
	)
	return err
}

func (r *FileRepository) GetByID(ctx context.Context, id, shopID string) (*models.File, error) {
	query := `SELECT id, shop_id, file_type, original_name, file_path, storage_key, file_size, file_size_bytes, created_at 
	          FROM files WHERE id = ? AND shop_id = ?`
	row := r.db.QueryRowContext(ctx, query, id, shopID)

	var f models.File
	err := row.Scan(&f.ID, &f.ShopID, &f.FileType, &f.OriginalName, &f.FilePath, &f.StorageKey, &f.FileSizeMB, &f.FileSizeBytes, &f.CreatedAt)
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
	query := `SELECT IFNULL(SUM(file_size_bytes), 0), COUNT(id) FROM files WHERE shop_id = ?`
	var totalBytes int64
	var count int64

	err := r.db.QueryRowContext(ctx, query, shopID).Scan(&totalBytes, &count)
	if err != nil {
		return nil, err
	}

	totalMB := float64(totalBytes) / (1024 * 1024)
	return &models.StorageUsageResponse{
		ShopID:     shopID,
		TotalBytes: totalBytes,
		TotalMB:    totalMB,
		TotalFiles: count,
	}, nil
}