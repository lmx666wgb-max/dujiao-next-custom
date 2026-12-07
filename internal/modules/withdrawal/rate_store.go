package withdrawal

import (
	"time"

	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	"github.com/dujiao-next/internal/shared/jsonmap"
	"github.com/shopspring/decimal"
)

// hydrateRateSnapshot 从 settings 读回最后一笔成功快照，避免重启后汇率立刻不可用。
func (s *Service) hydrateRateSnapshot() {
	if s == nil || s.settings == nil || s.rates == nil {
		return
	}
	s.rateHydrateOnce.Do(func() {
		raw, err := s.settings.GetByKey(constants.SettingKeyWithdrawalRateSnapshot)
		if err != nil {
			logger.Warnw("withdrawal_rate_snapshot_load_failed", "error", err)
			return
		}
		snapshot := rateSnapshotFromMap(raw)
		if snapshot == nil {
			return
		}
		s.rates.Restore(snapshot)
	})
}

func (s *Service) persistRateSnapshot() {
	if s == nil || s.settings == nil || s.rates == nil {
		return
	}
	snapshot := s.rates.Snapshot()
	if snapshot == nil {
		return
	}
	if _, err := s.settings.Update(constants.SettingKeyWithdrawalRateSnapshot, rateSnapshotToMap(snapshot)); err != nil {
		logger.Warnw("withdrawal_rate_snapshot_save_failed", "error", err)
	}
}

func rateSnapshotToMap(snapshot *rateSnapshot) map[string]interface{} {
	if snapshot == nil {
		return nil
	}
	providers := make([]map[string]interface{}, 0, len(snapshot.Providers))
	for _, provider := range snapshot.Providers {
		item := map[string]interface{}{
			"id":         provider.ID,
			"role":       provider.Role,
			"pair":       provider.Pair,
			"rate":       provider.Rate,
			"latency_ms": provider.LatencyMS,
			"status":     provider.Status,
			"error":      provider.Error,
		}
		if provider.AsOf != nil {
			item["as_of"] = provider.AsOf.UTC().Format(time.RFC3339Nano)
		}
		providers = append(providers, item)
	}
	return map[string]interface{}{
		"market_rate":     snapshot.MarketRate.String(),
		"source":          snapshot.Source,
		"kind":            snapshot.Kind,
		"status":          snapshot.Status,
		"quality":         snapshot.Quality,
		"warning":         snapshot.Warning,
		"error":           snapshot.Error,
		"fetched_at":      formatSnapshotTime(snapshot.FetchedAt),
		"last_attempt_at": formatSnapshotTime(snapshot.LastAttemptAt),
		"as_of":           formatSnapshotTime(snapshot.AsOf),
		"providers":       providers,
	}
}

func rateSnapshotFromMap(raw jsonmap.JSON) *rateSnapshot {
	if raw == nil {
		return nil
	}
	marketRate := decimalValue(raw["market_rate"], decimal.Zero)
	if marketRate.LessThanOrEqual(decimal.Zero) {
		return nil
	}
	snapshot := &rateSnapshot{
		MarketRate:    marketRate,
		Source:        stringValue(raw["source"], ""),
		Kind:          stringValue(raw["kind"], ""),
		Status:        stringValue(raw["status"], RateStatusFresh),
		Quality:       stringValue(raw["quality"], ""),
		Warning:       stringValue(raw["warning"], ""),
		Error:         stringValue(raw["error"], ""),
		FetchedAt:     parseSnapshotTime(raw["fetched_at"]),
		LastAttemptAt: parseSnapshotTime(raw["last_attempt_at"]),
		AsOf:          parseSnapshotTime(raw["as_of"]),
		Providers:     parseProviderStatuses(raw["providers"]),
	}
	if snapshot.Source == "" {
		return nil
	}
	return snapshot
}

func parseProviderStatuses(value interface{}) []RateProviderStatus {
	items := make([]interface{}, 0)
	switch typed := value.(type) {
	case []interface{}:
		items = typed
	case []map[string]interface{}:
		for _, item := range typed {
			items = append(items, item)
		}
	case []RateProviderStatus:
		copy := append([]RateProviderStatus(nil), typed...)
		return copy
	default:
		return nil
	}
	statuses := make([]RateProviderStatus, 0, len(items))
	for _, item := range items {
		raw := mapValue(item)
		if raw == nil {
			continue
		}
		status := RateProviderStatus{
			ID:        stringValue(raw["id"], ""),
			Role:      stringValue(raw["role"], ""),
			Pair:      stringValue(raw["pair"], ""),
			Rate:      stringValue(raw["rate"], ""),
			LatencyMS: int64(intValueDefault(raw["latency_ms"], 0)),
			Status:    stringValue(raw["status"], ""),
			Error:     stringValue(raw["error"], ""),
		}
		if asOf := parseSnapshotTime(raw["as_of"]); !asOf.IsZero() {
			status.AsOf = &asOf
		}
		statuses = append(statuses, status)
	}
	return statuses
}

func formatSnapshotTime(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339Nano)
}

func parseSnapshotTime(value interface{}) time.Time {
	switch typed := value.(type) {
	case time.Time:
		return typed
	case string:
		if typed == "" {
			return time.Time{}
		}
		for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
			if parsed, err := time.Parse(layout, typed); err == nil {
				return parsed
			}
		}
	}
	return time.Time{}
}
