package application

import (
	"github.com/dujiao-next/internal/modules/sourcecollect/contract"
	"github.com/dujiao-next/internal/modules/sourcecollect/domain"
	"github.com/shopspring/decimal"
)

func defaultImportSettings() *domain.ImportSettings {
	return &domain.ImportSettings{
		ID:                  1,
		DefaultInactive:     true,
		PriceMultiplier:     decimal.RequireFromString("1.15"),
		PriceRounding:       domain.RoundingRoundTenth,
		DefaultBindOnCreate: true,
		AutoSyncEnabled:     true,
		SyncIntervalMinutes: 30,
	}
}

// GetImportSettings 读取采集默认设置。
func (s *Service) GetImportSettings() (*domain.ImportSettings, error) {
	return s.repo.GetImportSettings()
}

// UpdateImportSettings 保存采集默认设置。
func (s *Service) UpdateImportSettings(input SettingsInput) (*domain.ImportSettings, error) {
	if !input.PriceMultiplier.IsPositive() || input.PriceMultiplier.GreaterThan(decimal.NewFromInt(1000)) {
		return nil, contract.ErrInvalid
	}
	rounding := input.PriceRounding
	if rounding != domain.RoundingNone && rounding != domain.RoundingRoundTenth && rounding != domain.RoundingCeilInt {
		return nil, contract.ErrInvalid
	}
	interval := input.SyncIntervalMinutes
	if interval < 1 || interval > 1440 {
		return nil, contract.ErrInvalid
	}
	settings := &domain.ImportSettings{
		ID:                  1,
		DefaultInactive:     input.DefaultInactive,
		PriceMultiplier:     input.PriceMultiplier.Round(4),
		PriceRounding:       rounding,
		DefaultBindOnCreate: input.DefaultBindOnCreate,
		AutoSyncEnabled:     input.AutoSyncEnabled,
		SyncIntervalMinutes: interval,
	}
	if err := s.repo.SaveImportSettings(settings); err != nil {
		return nil, err
	}
	return s.repo.GetImportSettings()
}

// ResetImportSettings 恢复默认设置。
func (s *Service) ResetImportSettings() (*domain.ImportSettings, error) {
	settings := defaultImportSettings()
	if err := s.repo.SaveImportSettings(settings); err != nil {
		return nil, err
	}
	return s.repo.GetImportSettings()
}
