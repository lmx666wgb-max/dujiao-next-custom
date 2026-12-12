package migrations

import (
	"errors"
	"testing"

	"github.com/dujiao-next/internal/constants"
	paymentdomain "github.com/dujiao-next/internal/modules/payment/domain"
	settingsstore "github.com/dujiao-next/internal/modules/settings/infrastructure/gormstore"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"gorm.io/gorm"
)

func TestEnsurePaymentChannelFeeBearerMigrationBackfillsLegacySetting(t *testing.T) {
	db := setupPaymentProviderRenameTestDB(t)

	channel := &paymentdomain.PaymentChannel{
		Name:         "legacy-customer-fee",
		ProviderType: constants.PaymentProviderOfficial,
		ChannelType:  constants.PaymentChannelTypeWechat,
	}
	if err := db.Create(channel).Error; err != nil {
		t.Fatalf("create channel: %v", err)
	}
	if err := db.Create(&settingsstore.SettingRecord{
		Key: legacyPaymentConfigSettingKey,
		ValueJSON: jsonmap.JSON{
			"customer_fee_enabled": true,
		},
	}).Error; err != nil {
		t.Fatalf("create legacy payment config: %v", err)
	}

	if err := ensurePaymentChannelFeeBearerMigration(); err != nil {
		t.Fatalf("run migration: %v", err)
	}

	var migrated paymentdomain.PaymentChannel
	if err := db.First(&migrated, channel.ID).Error; err != nil {
		t.Fatalf("reload channel: %v", err)
	}
	if migrated.FeeBearer != constants.PaymentFeeBearerCustomer {
		t.Fatalf("fee bearer want %s got %s", constants.PaymentFeeBearerCustomer, migrated.FeeBearer)
	}

	var legacy settingsstore.SettingRecord
	if err := db.First(&legacy, "key = ?", legacyPaymentConfigSettingKey).Error; err == nil {
		t.Fatal("legacy payment_config should be removed")
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		t.Fatalf("check legacy setting: %v", err)
	}

	// 再跑一次必须只走 marker，不能覆盖已经生效的渠道配置。
	if err := db.Model(&paymentdomain.PaymentChannel{}).
		Where("id = ?", channel.ID).
		Update("fee_bearer", constants.PaymentFeeBearerMerchant).Error; err != nil {
		t.Fatalf("set merchant after migration: %v", err)
	}
	if err := ensurePaymentChannelFeeBearerMigration(); err != nil {
		t.Fatalf("run migration again: %v", err)
	}
	if err := db.First(&migrated, channel.ID).Error; err != nil {
		t.Fatalf("reload channel after second run: %v", err)
	}
	if migrated.FeeBearer != constants.PaymentFeeBearerMerchant {
		t.Fatalf("second migration must be a no-op, got %s", migrated.FeeBearer)
	}
}

func TestEnsurePaymentChannelFeeBearerMigrationDefaultsMerchant(t *testing.T) {
	db := setupPaymentProviderRenameTestDB(t)

	channel := &paymentdomain.PaymentChannel{
		Name:         "legacy-default-fee",
		ProviderType: constants.PaymentProviderOfficial,
		ChannelType:  constants.PaymentChannelTypeAlipay,
	}
	if err := db.Create(channel).Error; err != nil {
		t.Fatalf("create channel: %v", err)
	}

	if err := ensurePaymentChannelFeeBearerMigration(); err != nil {
		t.Fatalf("run migration: %v", err)
	}

	var migrated paymentdomain.PaymentChannel
	if err := db.First(&migrated, channel.ID).Error; err != nil {
		t.Fatalf("reload channel: %v", err)
	}
	if migrated.FeeBearer != constants.PaymentFeeBearerMerchant {
		t.Fatalf("fee bearer want %s got %s", constants.PaymentFeeBearerMerchant, migrated.FeeBearer)
	}
}
