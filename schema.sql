CREATE TABLE IF NOT EXISTS files (
    id VARCHAR(36) PRIMARY KEY,
    shop_id VARCHAR(64) NOT NULL,
    file_type ENUM('image', 'video', 'document') NOT NULL,
    original_name VARCHAR(255) NOT NULL,
    file_path VARCHAR(500) NOT NULL,
    storage_key VARCHAR(255) NOT NULL,
    file_size DECIMAL(10, 4) NOT NULL,
    file_size_bytes BIGINT NOT NULL,
    created_at DATETIME NOT NULL,
    INDEX idx_shop_id (shop_id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;