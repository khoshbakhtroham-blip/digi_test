-- +goose Up
-- این بخش وقتی migration اجرا می‌شود

CREATE TABLE products (
                          id BIGINT AUTO_INCREMENT PRIMARY KEY,
                          name VARCHAR(255) NOT NULL,
                          description TEXT,
                          price DOUBLE NOT NULL,
                          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- +goose Down
-- این بخش برای rollback است

DROP TABLE products;
