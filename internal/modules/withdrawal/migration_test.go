package withdrawal

import (
	"testing"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/shared/jsonmap"
)

type legacyMigrationSettings struct {
	values map[string]jsonmap.JSON
}

func (s *legacyMigrationSettings) GetByKey(key string) (jsonmap.JSON, error) {
	return s.values[key], nil
}

func (s *legacyMigrationSettings) Update(key string, value map[string]interface{}) (jsonmap.JSON, error) {
	s.values[key] = jsonmap.JSON(value)
	return s.values[key], nil
}

func TestMigrateLegacyAffiliateWithdrawal(t *testing.T) {
	settings := &legacyMigrationSettings{values: map[string]jsonmap.JSON{
		constants.SettingKeyWithdrawalConfig: {},
		constants.SettingKeyAffiliateConfig: {
			"min_withdraw_amount": 6.74,
			"withdraw_channels":   []interface{}{"支付宝"},
		},
	}}
	service := NewService(settings)

	migrated, err := service.MigrateLegacyAffiliateWithdrawal()
	if err != nil {
		t.Fatal(err)
	}
	if !migrated {
		t.Fatal("expected legacy config to migrate")
	}
	cfg := DecodeConfig(settings.values[constants.SettingKeyWithdrawalConfig])
	if cfg.Alipay.MinAmount.StringFixed(2) != "7.00" || cfg.USDT.MinAmount.StringFixed(2) != "7.00" {
		t.Fatalf("minimum not rounded up: alipay=%s usdt=%s", cfg.Alipay.MinAmount, cfg.USDT.MinAmount)
	}
	if !cfg.Alipay.Enabled || cfg.USDT.Enabled {
		t.Fatalf("channel migration wrong: alipay=%v usdt=%v", cfg.Alipay.Enabled, cfg.USDT.Enabled)
	}
}

func TestMigrateLegacyAffiliateWithdrawalDoesNotOverrideNewConfig(t *testing.T) {
	current := ConfigToMap(DefaultConfig())
	settings := &legacyMigrationSettings{values: map[string]jsonmap.JSON{
		constants.SettingKeyWithdrawalConfig: current,
		constants.SettingKeyAffiliateConfig: {
			"min_withdraw_amount": 99,
			"withdraw_channels":   []interface{}{"usdt_trc20"},
		},
	}}
	service := NewService(settings)

	migrated, err := service.MigrateLegacyAffiliateWithdrawal()
	if err != nil {
		t.Fatal(err)
	}
	if migrated {
		t.Fatal("must not override an existing withdrawal config")
	}
	cfg := DecodeConfig(settings.values[constants.SettingKeyWithdrawalConfig])
	if cfg.Alipay.MinAmount.StringFixed(2) != "10.00" || cfg.USDT.MinAmount.StringFixed(2) != "2.00" {
		t.Fatalf("existing config changed: alipay=%s usdt=%s", cfg.Alipay.MinAmount, cfg.USDT.MinAmount)
	}
}

func TestMigrateLegacyAffiliateWithdrawalIgnoresEmptyLegacyFields(t *testing.T) {
	settings := &legacyMigrationSettings{values: map[string]jsonmap.JSON{
		constants.SettingKeyWithdrawalConfig: {},
		constants.SettingKeyAffiliateConfig: {
			"enabled":         true,
			"commission_rate": 20,
		},
	}}
	service := NewService(settings)

	migrated, err := service.MigrateLegacyAffiliateWithdrawal()
	if err != nil {
		t.Fatal(err)
	}
	if migrated {
		t.Fatal("empty legacy withdrawal fields must not migrate")
	}
}
