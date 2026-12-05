package gormstore

import (
	"errors"

	fulfillmentcontract "github.com/dujiao-next/internal/modules/fulfillment/contract"
	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Store 是交付记录端口的 GORM 实现。
type Store struct{ db *gorm.DB }

var _ fulfillmentcontract.Store = (*Store)(nil)

func New(db *gorm.DB) *Store { return &Store{db: db} }

// Create 创建交付记录
func (r *Store) Create(fulfillment *fulfillmentdomain.Fulfillment) error {
	return r.db.Create(fulfillment).Error
}

// Update 更新交付记录
func (r *Store) Update(fulfillment *fulfillmentdomain.Fulfillment) error {
	return r.db.Save(fulfillment).Error
}

// GetByOrderID 根据订单 ID 获取交付记录(不存在返回 nil, nil),不加锁。
func (r *Store) GetByOrderID(orderID uint) (*fulfillmentdomain.Fulfillment, error) {
	var existing fulfillmentdomain.Fulfillment
	if err := r.db.Where("deleted_at IS NULL AND order_id = ?", orderID).First(&existing).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &existing, nil
}

// FindByOrderIDForUpdate 用于事务内的存在性检查,加 SELECT ... FOR UPDATE 行锁防止并发双重交付。
// 返回 (record, found, err)。
func (r *Store) FindByOrderIDForUpdate(orderID uint) (*fulfillmentdomain.Fulfillment, bool, error) {
	var existing fulfillmentdomain.Fulfillment
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("deleted_at IS NULL AND order_id = ?", orderID).
		First(&existing).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &existing, true, nil
}

// CreateRevision 创建交付版本快照。
func (r *Store) CreateRevision(revision *fulfillmentdomain.FulfillmentRevision) error {
	return r.db.Create(revision).Error
}

// ListRevisionsByOrderID 按版本倒序返回后台版本记录。
func (r *Store) ListRevisionsByOrderID(orderID uint) ([]fulfillmentdomain.FulfillmentRevision, error) {
	var rows []fulfillmentdomain.FulfillmentRevision
	if err := r.db.Where("order_id = ?", orderID).Order("version DESC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// CreateTemplate 创建交付模板。
func (r *Store) CreateTemplate(template *fulfillmentdomain.DeliveryTemplate) error {
	return r.db.Create(template).Error
}

// UpdateTemplate 更新交付模板。
func (r *Store) UpdateTemplate(template *fulfillmentdomain.DeliveryTemplate) error {
	return r.db.Save(template).Error
}

// DeleteTemplate 软删除交付模板。
func (r *Store) DeleteTemplate(id uint) error {
	return r.db.Delete(&fulfillmentdomain.DeliveryTemplate{}, id).Error
}

// GetTemplateByID 获取未删除的交付模板。
func (r *Store) GetTemplateByID(id uint) (*fulfillmentdomain.DeliveryTemplate, error) {
	var template fulfillmentdomain.DeliveryTemplate
	if err := r.db.Where("deleted_at IS NULL AND id = ?", id).First(&template).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &template, nil
}

// ListTemplates 返回全部未删除模板，默认模板优先。
func (r *Store) ListTemplates() ([]fulfillmentdomain.DeliveryTemplate, error) {
	var rows []fulfillmentdomain.DeliveryTemplate
	if err := r.db.Where("deleted_at IS NULL").
		Order("is_default DESC, updated_at DESC, id DESC").
		Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

// ClearDefaultTemplates 取消全部默认标记。
func (r *Store) ClearDefaultTemplates() error {
	return r.db.Model(&fulfillmentdomain.DeliveryTemplate{}).
		Where("deleted_at IS NULL AND is_default = ?", true).
		Update("is_default", false).Error
}
