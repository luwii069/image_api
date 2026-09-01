package migrations

import (
	"database/sql"
	"log"
)

func RunMigrations(db *sql.DB) error {
	query := `
	CREATE TABLE IF NOT EXISTS files (
		id VARCHAR(191) NOT NULL,
		shop_id VARCHAR(191) NOT NULL,
		file_type VARCHAR(191) NOT NULL,
		original_name VARCHAR(255) NOT NULL,
		file_path VARCHAR(255) NOT NULL,
		file_size DECIMAL(8,2) NOT NULL,
		mime_type VARCHAR(255) NOT NULL,
		metadata JSON DEFAULT NULL,
		created_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		PRIMARY KEY (id),
		INDEX idx_files_shop_id (shop_id)
	) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;`

	_, err := db.Exec(query)
	if err != nil {
		return err
	}

	log.Println("[Migration] Checked/Applied files table schema successfully.")
	return nil
}
