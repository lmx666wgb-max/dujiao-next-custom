package container

import (
	ordercontract "github.com/dujiao-next/internal/modules/order/contract"
	walletgormstore "github.com/dujiao-next/internal/modules/wallet/infrastructure/gormstore"

	"github.com/shopspring/decimal"
)

// wireServiceDependencies 收口构造后才能建立的双向或延迟依赖。
func (c *Container) wireServiceDependencies() {
	c.UserAuthService.SetMemberLevelService(c.MemberLevelService)
	c.UserAuthService.SetTelegramPlaceholderAccountGuard(placeholderAccountGuard{orders: c.OrderStore, wallets: c.WalletRepo})
	c.OrderRefundService.SetResellerAccounting(c.ResellerAccountingLedger)
	c.PaymentService.SetMemberLevelService(c.MemberLevelService)
	c.PaymentService.SetProcurementService(c.ProcurementOrderService)
	c.PaymentService.SetDownstreamCallbackService(c.DownstreamCallbackService)
	c.FulfillmentService.SetDownstreamCallbackService(c.DownstreamCallbackService)
}

type placeholderAccountGuard struct {
	orders  ordercontract.Store
	wallets *walletgormstore.Store
}

func (g placeholderAccountGuard) HasOrdersOrAssets(userID uint) (bool, error) {
	if userID == 0 {
		return false, nil
	}
	if g.orders != nil {
		_, total, err := g.orders.ListByUser(ordercontract.ListFilter{Page: 1, PageSize: 1, UserID: userID})
		if err != nil {
			return false, err
		}
		if total > 0 {
			return true, nil
		}
	}
	if g.wallets != nil {
		account, err := g.wallets.GetAccountByUserID(userID)
		if err != nil {
			return false, err
		}
		if account != nil && account.Balance.Decimal.GreaterThan(decimal.Zero) {
			return true, nil
		}
	}
	return false, nil
}
