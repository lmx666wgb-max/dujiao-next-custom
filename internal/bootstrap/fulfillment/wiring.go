package fulfillmentwiring

import (
	"errors"
	"fmt"

	fulfillmentapp "github.com/dujiao-next/internal/modules/fulfillment/application"
	fulfillmentdomain "github.com/dujiao-next/internal/modules/fulfillment/domain"
	orderapp "github.com/dujiao-next/internal/modules/order/application"
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"

	fulfillmenttransport "github.com/dujiao-next/internal/modules/fulfillment/transport/http"
)

type fulfillmentAdminServiceAdapter struct {
	svc *fulfillmentapp.Service
}

func (a fulfillmentAdminServiceAdapter) CreateManual(input fulfillmenttransport.CreateManualInput) (*fulfillmentdomain.Fulfillment, error) {
	res, err := a.svc.CreateManual(fulfillmentapp.CreateManualInput{
		OrderID:      input.OrderID,
		AdminID:      input.AdminID,
		Payload:      input.Payload,
		CardsText:    input.CardsText,
		TemplateID:   input.TemplateID,
		DeliveryData: input.DeliveryData,
		ChangeNote:   input.ChangeNote,
	})
	return res, mapFulfillmentTransportError(err)
}

func (a fulfillmentAdminServiceAdapter) UpdateManual(input fulfillmenttransport.UpdateManualInput) (*fulfillmentdomain.Fulfillment, error) {
	res, err := a.svc.UpdateManual(fulfillmentapp.UpdateManualInput{
		OrderID:      input.OrderID,
		AdminID:      input.AdminID,
		Payload:      input.Payload,
		CardsText:    input.CardsText,
		TemplateID:   input.TemplateID,
		DeliveryData: input.DeliveryData,
		ChangeNote:   input.ChangeNote,
	})
	return res, mapFulfillmentTransportError(err)
}

func (a fulfillmentAdminServiceAdapter) ListRevisions(orderID uint) ([]fulfillmentdomain.FulfillmentRevision, error) {
	return a.svc.ListRevisions(orderID)
}

func (a fulfillmentAdminServiceAdapter) ListTemplates(input fulfillmenttransport.TemplateListInput) ([]fulfillmentdomain.DeliveryTemplate, int64, error) {
	return a.svc.ListTemplates(fulfillmentapp.TemplateListInput{
		Page:     input.Page,
		PageSize: input.PageSize,
		Search:   input.Search,
		Enabled:  input.Enabled,
	})
}

func (a fulfillmentAdminServiceAdapter) GetTemplate(id uint) (*fulfillmentdomain.DeliveryTemplate, error) {
	res, err := a.svc.GetTemplate(id)
	return res, mapFulfillmentTransportError(err)
}

func (a fulfillmentAdminServiceAdapter) CreateTemplate(input fulfillmenttransport.TemplateInput) (*fulfillmentdomain.DeliveryTemplate, error) {
	res, err := a.svc.CreateTemplate(fulfillmentapp.TemplateInput{
		Name:          input.Name,
		ScopeType:     input.ScopeType,
		ScopeIDs:      input.ScopeIDs,
		DeliveryTypes: input.DeliveryTypes,
		Content:       input.Content,
		IsDefault:     input.IsDefault,
		Enabled:       input.Enabled,
		AdminID:       input.AdminID,
	})
	return res, mapFulfillmentTransportError(err)
}

func (a fulfillmentAdminServiceAdapter) UpdateTemplate(input fulfillmenttransport.TemplateInput) (*fulfillmentdomain.DeliveryTemplate, error) {
	res, err := a.svc.UpdateTemplate(fulfillmentapp.TemplateInput{
		ID:            input.ID,
		Name:          input.Name,
		ScopeType:     input.ScopeType,
		ScopeIDs:      input.ScopeIDs,
		DeliveryTypes: input.DeliveryTypes,
		Content:       input.Content,
		IsDefault:     input.IsDefault,
		Enabled:       input.Enabled,
		AdminID:       input.AdminID,
	})
	return res, mapFulfillmentTransportError(err)
}

func (a fulfillmentAdminServiceAdapter) DeleteTemplate(id uint) error {
	return mapFulfillmentTransportError(a.svc.DeleteTemplate(id))
}

func (a fulfillmentAdminServiceAdapter) PreviewTemplate(input fulfillmenttransport.TemplatePreviewInput) (*fulfillmenttransport.TemplatePreviewResult, error) {
	res, err := a.svc.PreviewTemplate(fulfillmentapp.TemplatePreviewInput{
		TemplateID:   input.TemplateID,
		Content:      input.Content,
		OrderID:      input.OrderID,
		CardsText:    input.CardsText,
		DeliveryData: input.DeliveryData,
		Payload:      input.Payload,
	})
	if err != nil {
		return nil, mapFulfillmentTransportError(err)
	}
	return &fulfillmenttransport.TemplatePreviewResult{
		Content:   res.Content,
		Warnings:  res.Warnings,
		Template:  res.Template,
		Variables: res.Variables,
	}, nil
}

type fulfillmentAdminOrderAdapter struct {
	orders *orderapp.OrderService
}

func (a fulfillmentAdminOrderAdapter) GetOrderForAdmin(orderID uint) (*orderdomain.Order, error) {
	order, err := a.orders.GetOrderForAdmin(orderID)
	return order, mapFulfillmentTransportError(err)
}

func mapFulfillmentTransportError(err error) error {
	if err == nil {
		return nil
	}
	for _, mapping := range []struct {
		source error
		target error
	}{
		{fulfillmentapp.ErrFulfillmentExists, fulfillmenttransport.ErrFulfillmentExists},
		{fulfillmentapp.ErrFulfillmentNotFound, fulfillmenttransport.ErrFulfillmentNotFound},
		{fulfillmentapp.ErrFulfillmentInvalid, fulfillmenttransport.ErrFulfillmentInvalid},
		{fulfillmentapp.ErrOrderStatusInvalid, fulfillmenttransport.ErrOrderStatusInvalid},
		{fulfillmentapp.ErrOrderNotFound, fulfillmenttransport.ErrOrderNotFound},
		{fulfillmentapp.ErrTemplateInvalid, fulfillmenttransport.ErrTemplateInvalid},
		{fulfillmentapp.ErrTemplateNotFound, fulfillmenttransport.ErrTemplateNotFound},
	} {
		if errors.Is(err, mapping.source) {
			return fmt.Errorf("%w: %v", mapping.target, err)
		}
	}
	return err
}
