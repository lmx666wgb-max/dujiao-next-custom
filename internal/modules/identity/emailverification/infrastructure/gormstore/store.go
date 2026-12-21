package emailverificationstore

import (
	"errors"
	"time"

	emailverificationdomain "github.com/dujiao-next/internal/modules/identity/emailverification/domain"

	"gorm.io/gorm"
)

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (store *Store) Create(code *emailverificationdomain.Code) error {
	return store.db.Create(code).Error
}

func (store *Store) GetLatest(email, purpose string) (*emailverificationdomain.Code, error) {
	var record emailverificationdomain.Code
	if err := store.db.Where("email = ? AND purpose = ? AND deleted_at IS NULL", email, purpose).
		Order("sent_at desc, id desc").
		First(&record).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (store *Store) MarkVerified(id uint, verifiedAt time.Time) (bool, error) {
	result := store.db.Model(&emailverificationdomain.Code{}).
		Where("id = ? AND deleted_at IS NULL AND verified_at IS NULL", id).
		Update("verified_at", verifiedAt)
	return result.RowsAffected == 1, result.Error
}

func (store *Store) Delete(id uint) error {
	return store.db.Model(&emailverificationdomain.Code{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", time.Now()).Error
}

func (store *Store) ReserveAttempt(id uint, maxAttempts int) (bool, error) {
	query := store.db.Model(&emailverificationdomain.Code{}).
		Where("id = ? AND deleted_at IS NULL AND verified_at IS NULL", id)
	if maxAttempts > 0 {
		query = query.Where("attempt_count < ?", maxAttempts)
	}
	result := query.UpdateColumn("attempt_count", gorm.Expr("attempt_count + 1"))
	return result.RowsAffected == 1, result.Error
}

func (store *Store) CountActiveAttempts(email, purpose string, now time.Time) (int64, error) {
	var count int64
	err := store.db.Transaction(func(tx *gorm.DB) error {
		var latestVerified struct {
			VerifiedAt *time.Time
		}
		if err := tx.Model(&emailverificationdomain.Code{}).
			Select("verified_at").
			Where("email = ? AND purpose = ? AND deleted_at IS NULL AND verified_at IS NOT NULL", email, purpose).
			Order("verified_at DESC").
			Limit(1).
			Scan(&latestVerified).Error; err != nil {
			return err
		}

		baseQuery := func() *gorm.DB {
			query := tx.Model(&emailverificationdomain.Code{}).
				Where("email = ? AND purpose = ? AND deleted_at IS NULL AND verified_at IS NULL", email, purpose)
			if latestVerified.VerifiedAt != nil {
				query = query.Where("sent_at > ?", *latestVerified.VerifiedAt)
			}
			return query
		}

		// 只要当前仍有未过期的验证码，就视为同一轮连续重发：统计自上次验证成功以来的
		// 全部未核销发送次数（包含已先过期的旧记录），避免第 3 次切到备用通道后，
		// 因前两次先过期导致计数回落而误切回主通道。
		var activeCount int64
		if err := baseQuery().Where("expires_at > ?", now).Count(&activeCount).Error; err != nil {
			return err
		}
		if activeCount == 0 {
			count = 0
			return nil
		}
		return baseQuery().Count(&count).Error
	})
	return count, err
}
