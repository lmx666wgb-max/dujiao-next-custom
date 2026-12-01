package gormstore

import (
	"context"
	"time"

	"github.com/dujiao-next/internal/modules/arrivalreminder/domain"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) UpsertActive(ctx context.Context, userID, productID uint, email, locale string) error {
	now := time.Now()
	return s.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "product_id"}},
		DoUpdates: clause.Assignments(map[string]interface{}{
			"email":           email,
			"locale":          locale,
			"status":          domain.ReminderStatusActive,
			"notified_at":     nil,
			"last_checked_at": nil,
			"updated_at":      now,
		}),
	}).Create(&domain.Reminder{
		UserID:    userID,
		ProductID: productID,
		Email:     email,
		Locale:    locale,
		Status:    domain.ReminderStatusActive,
	}).Error
}

func (s *Store) Disable(ctx context.Context, userID, productID uint) error {
	return s.db.WithContext(ctx).
		Model(&domain.Reminder{}).
		Where("user_id = ? AND product_id = ?", userID, productID).
		Update("status", domain.ReminderStatusCanceled).Error
}

func (s *Store) ListSubscribedProductIDs(ctx context.Context, userID uint, productIDs []uint) ([]uint, error) {
	if len(productIDs) == 0 {
		return []uint{}, nil
	}
	var ids []uint
	err := s.db.WithContext(ctx).
		Model(&domain.Reminder{}).
		Where("user_id = ? AND status = ? AND product_id IN ?", userID, domain.ReminderStatusActive, productIDs).
		Pluck("product_id", &ids).Error
	return ids, err
}

func (s *Store) ListPending(ctx context.Context, checkedBefore time.Time, limit int) ([]domain.Reminder, error) {
	if limit <= 0 || limit > 500 {
		limit = 200
	}
	var items []domain.Reminder
	err := s.db.WithContext(ctx).
		Where("status = ?", domain.ReminderStatusActive).
		Where("last_checked_at IS NULL OR last_checked_at < ?", checkedBefore).
		Order("updated_at ASC").
		Limit(limit).
		Find(&items).Error
	return items, err
}

func (s *Store) MarkChecked(ctx context.Context, reminderID uint, checkedAt time.Time) error {
	return s.db.WithContext(ctx).
		Model(&domain.Reminder{}).
		Where("id = ? AND status = ?", reminderID, domain.ReminderStatusActive).
		Update("last_checked_at", checkedAt).Error
}

func (s *Store) MarkNotified(ctx context.Context, reminderID uint, notifiedAt time.Time) error {
	return s.db.WithContext(ctx).
		Model(&domain.Reminder{}).
		Where("id = ? AND status = ?", reminderID, domain.ReminderStatusActive).
		Updates(map[string]interface{}{
			"status":          domain.ReminderStatusNotified,
			"notified_at":     notifiedAt,
			"last_checked_at": notifiedAt,
		}).Error
}
