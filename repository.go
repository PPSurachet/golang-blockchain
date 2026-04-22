package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type ChantRepository struct {
	db *gorm.DB
}

func NewChantRepository(path string) (*ChantRepository, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}

	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(&Chant{}); err != nil {
		return nil, err
	}

	return &ChantRepository{db: db}, nil
}

func (r *ChantRepository) Create(ctx context.Context, chant *Chant) error {
	return r.db.WithContext(ctx).Create(chant).Error
}

func (r *ChantRepository) CreateOrIgnore(ctx context.Context, chant *Chant) error {
	return r.db.WithContext(ctx).FirstOrCreate(chant, Chant{ID: chant.ID}).Error
}

func (r *ChantRepository) GetByID(ctx context.Context, chantID string) (Chant, error) {
	var chant Chant
	err := r.db.WithContext(ctx).First(&chant, "id = ?", chantID).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Chant{}, ErrNotFound
	}
	if err != nil {
		return Chant{}, err
	}
	return chant, nil
}

func (r *ChantRepository) List(ctx context.Context, search string, page, pageSize int) ([]Chant, int64, error) {
	query := r.db.WithContext(ctx).Model(&Chant{})
	search = strings.TrimSpace(search)
	if search != "" {
		like := fmt.Sprintf("%%%s%%", strings.ToLower(search))
		query = query.Where("LOWER(title) LIKE ?", like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	var chants []Chant
	if err := query.Order("created_at desc").Offset(offset).Limit(pageSize).Find(&chants).Error; err != nil {
		return nil, 0, err
	}

	return chants, total, nil
}

func (r *ChantRepository) WithTransaction(ctx context.Context, fn func(txRepo *ChantRepository) error) error {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}

	txRepo := &ChantRepository{db: tx}
	if err := fn(txRepo); err != nil {
		tx.Rollback()
		return err
	}

	return tx.Commit().Error
}
