package repository

import (
	"gorm.io/gorm"
)

// Cache table for Redis-like storage
type Cache struct {
	ID         uint      `gorm:"primaryKey"`
	CacheKey   string    `gorm:"size:255;uniqueIndex;not null"`
	CacheValue string    `gorm:"type:text"`
	ExpiresAt  time.Time `gorm:"index"`
}

// SQLStore implements Redis-like operations using SQL
type SQLStore struct {
	db *gorm.DB
}

func NewSQLStore(db *gorm.DB) *SQLStore {
	return &SQLStore{db: db}
}

func (s *SQLStore) Set(key string, value string, ttl time.Duration) error {
	expiresAt := time.Now().Add(ttl)

	// Use ON CONFLICT for PostgreSQL or INSERT ... ON DUPLICATE KEY UPDATE for MySQL
	return s.db.Exec(`
		INSERT INTO cache (cache_key, cache_value, expires_at)
		VALUES (?, ?, ?)
		ON DUPLICATE KEY UPDATE cache_value = VALUES(cache_value), expires_at = VALUES(expires_at)
	`, key, value, expiresAt).Error
}

func (s *SQLStore) Get(key string) (string, error) {
	var cache Cache
	err := s.db.Where("cache_key = ?", key).
		Where("expires_at > ?", time.Now()).
		First(&cache).Error

	if err != nil {
		return "", err
	}

	return cache.CacheValue, nil
}

func (s *SQLStore) Del(key string) error {
	return s.db.Where("cache_key = ?", key).Delete(&Cache{}).Error
}
