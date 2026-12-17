package application

import (
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/constants"
	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	orderapp "github.com/dujiao-next/internal/modules/order/application"
	ordercontract "github.com/dujiao-next/internal/modules/order/contract"
	"github.com/dujiao-next/internal/shared/jsonmap"

	"github.com/dujiao-next/internal/logger"
)

// UpdateManualInput 修改已有人工发货内容。
type UpdateManualInput struct {
	OrderID      uint
	AdminID      uint
	Payload      string
	CardsText    string
	TemplateID   *uint
	DeliveryData jsonmap.JSON
	ChangeNote   string
}

// UpdateManual 修改发货：写 payload + cards_text + 新版本快照；买家仍只看到最新内容。
func (s *Service) UpdateManual(input UpdateManualInput) (*fulfillmentdomain.Fulfillment, error) {
	if input.OrderID == 0 || input.AdminID == 0 {
		return nil, ErrFulfillmentInvalid
	}
	order, err := s.orderStore.GetByID(input.OrderID)
	if err != nil {
		return nil, ErrOrderFetchFailed
	}
	if order == nil {
		return nil, ErrOrderNotFound
	}
	if order.Status == constants.OrderStatusCanceled || order.Status == constants.OrderStatusRefunded || order.Status == constants.OrderStatusPendingPayment {
		return nil, ErrOrderStatusInvalid
	}
	existing, err := s.fulfillmentRepo.GetByOrderID(input.OrderID)
	if err != nil {
		return nil, err
	}
	if existing == nil {
		return nil, ErrFulfillmentNotFound
	}

	now := time.Now()
	prepared, err := s.prepareManualDelivery(order, CreateManualInput{
		OrderID:      input.OrderID,
		AdminID:      input.AdminID,
		Payload:      input.Payload,
		CardsText:    input.CardsText,
		TemplateID:   input.TemplateID,
		DeliveryData: input.DeliveryData,
		ChangeNote:   input.ChangeNote,
	}, now)
	if err != nil {
		return nil, err
	}
	deliveryData := normalizeManualDeliveryData(input.DeliveryData)

	var updated *fulfillmentdomain.Fulfillment
	err = s.orderStore.WithinTransaction(func(tx ordercontract.Transaction) error {
		lockedOrder, err := tx.Orders().GetByIDForUpdate(input.OrderID)
		if err != nil {
			return err
		}
		if lockedOrder == nil || lockedOrder.Status == constants.OrderStatusCanceled || lockedOrder.Status == constants.OrderStatusRefunded {
			return ErrOrderStatusInvalid
		}
		locked, found, err := tx.Fulfillments().FindByOrderIDForUpdate(input.OrderID)
		if err != nil {
			return err
		}
		if !found || locked == nil {
			return ErrFulfillmentNotFound
		}
		version := locked.CurrentVersion
		if version < 1 {
			version = 1
		}
		locked.Payload = prepared.Payload
		locked.CardsText = prepared.CardsText
		locked.LogisticsJSON = deliveryData
		locked.CurrentVersion = version + 1
		locked.UpdatedAt = now
		locked.DeliveredBy = &input.AdminID
		applyTemplateSnapshot(locked, prepared)
		if err := tx.Fulfillments().Update(locked); err != nil {
			return ErrFulfillmentCreateFailed
		}
		if err := tx.Fulfillments().CreateRevision(newFulfillmentRevision(locked, input.AdminID, input.ChangeNote, now)); err != nil {
			return ErrFulfillmentCreateFailed
		}
		updated = locked
		return nil
	})
	if err != nil {
		switch {
		case errors.Is(err, ErrFulfillmentNotFound):
			return nil, ErrFulfillmentNotFound
		case errors.Is(err, ErrOrderStatusInvalid):
			return nil, ErrOrderStatusInvalid
		default:
			return nil, ErrFulfillmentCreateFailed
		}
	}

	if s.orderQueue != nil {
		targetOrderID := input.OrderID
		if order.ParentID != nil {
			targetOrderID = *order.ParentID
		}
		if _, err := orderapp.EnqueueStatusEmailTaskIfEligible(s.orderStore, s.orderQueue, s.settingService, s.defaultEmailConfig, targetOrderID, constants.OrderStatusDelivered); err != nil {
			logger.Warnw("fulfillment_update_enqueue_email_failed",
				"order_id", input.OrderID,
				"target_order_id", targetOrderID,
				"error", err,
			)
		}
	}
	return updated, nil
}

// ListRevisions 返回后台发货版本记录。
func (s *Service) ListRevisions(orderID uint) ([]fulfillmentdomain.FulfillmentRevision, error) {
	if orderID == 0 {
		return nil, ErrFulfillmentInvalid
	}
	return s.fulfillmentRepo.ListRevisionsByOrderID(orderID)
}

// NormalizeCardsText 只做首尾空白清理，保留卡密内部换行。
func NormalizeCardsText(value string) string {
	return strings.TrimSpace(value)
}
