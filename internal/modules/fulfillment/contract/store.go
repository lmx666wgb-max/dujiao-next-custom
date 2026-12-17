package contract

import fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"

// Store 是发货记录持久化端口。
type Store interface {
	Create(fulfillment *fulfillmentdomain.Fulfillment) error
	Update(fulfillment *fulfillmentdomain.Fulfillment) error
	GetByOrderID(orderID uint) (*fulfillmentdomain.Fulfillment, error)
	FindByOrderIDForUpdate(orderID uint) (*fulfillmentdomain.Fulfillment, bool, error)

	CreateRevision(revision *fulfillmentdomain.FulfillmentRevision) error
	ListRevisionsByOrderID(orderID uint) ([]fulfillmentdomain.FulfillmentRevision, error)

	CreateTemplate(template *fulfillmentdomain.DeliveryTemplate) error
	UpdateTemplate(template *fulfillmentdomain.DeliveryTemplate) error
	DeleteTemplate(id uint) error
	GetTemplateByID(id uint) (*fulfillmentdomain.DeliveryTemplate, error)
	ListTemplates() ([]fulfillmentdomain.DeliveryTemplate, error)
	ClearDefaultTemplates() error
}
