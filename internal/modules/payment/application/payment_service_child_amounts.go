package application

import (
	orderdomain "github.com/dujiao-next/internal/modules/order/domain"
	"github.com/dujiao-next/internal/shared/money"

	"github.com/shopspring/decimal"
)

// childPaidAllocation 是单个子订单在父订单付款完成后的金额拆分。
type childPaidAllocation struct {
	Wallet decimal.Decimal
	Online decimal.Decimal
}

// allocateChildPaidAmounts 把父订单的钱包/在线实付金额分配到各子订单。
//
// 约束：
//   - 每个子订单 wallet + online 必须等于该子订单的应付金额；
//   - 所有子订单 wallet 之和等于父订单 wallet_paid_amount；
//   - 差额由最后一个子订单吸收，避免除法四舍五入造成总分不一致。
func allocateChildPaidAmounts(children []orderdomain.Order, parentTotal, walletPaid decimal.Decimal) []childPaidAllocation {
	if len(children) == 0 {
		return nil
	}
	total := parentTotal.Round(2)
	if total.LessThanOrEqual(decimal.Zero) {
		total = decimal.Zero
		for idx := range children {
			total = total.Add(children[idx].TotalAmount.Decimal.Round(2))
		}
	}
	wallet := walletPaid.Round(2)
	if wallet.LessThan(decimal.Zero) {
		wallet = decimal.Zero
	}
	if wallet.GreaterThan(total) {
		wallet = total
	}

	allocations := make([]childPaidAllocation, len(children))
	remainingWallet := wallet
	for idx := range children {
		childTotal := children[idx].TotalAmount.Decimal.Round(2)
		if childTotal.LessThan(decimal.Zero) {
			childTotal = decimal.Zero
		}
		childWallet := decimal.Zero
		if total.GreaterThan(decimal.Zero) {
			childWallet = wallet.Mul(childTotal).Div(total).Round(2)
		}
		if childWallet.GreaterThan(childTotal) {
			childWallet = childTotal
		}
		if childWallet.GreaterThan(remainingWallet) {
			childWallet = remainingWallet
		}
		if idx == len(children)-1 {
			childWallet = remainingWallet
			if childWallet.GreaterThan(childTotal) {
				childWallet = childTotal
			}
		}
		childOnline := childTotal.Sub(childWallet).Round(2)
		if childOnline.LessThan(decimal.Zero) {
			childOnline = decimal.Zero
		}
		allocations[idx] = childPaidAllocation{Wallet: childWallet, Online: childOnline}
		remainingWallet = remainingWallet.Sub(childWallet).Round(2)
	}
	return allocations
}

func childPaidMoney(amount decimal.Decimal) money.Amount {
	return money.FromDecimal(amount.Round(2))
}
