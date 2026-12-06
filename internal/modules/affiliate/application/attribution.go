package application

import (
	"net/url"
	"path"
	"strings"
	"time"

	affiliatedomain "github.com/dujiao-next/internal/modules/affiliate/domain"

	"github.com/dujiao-next/internal/constants"
)

// ResolveOrderAffiliateSnapshot 解析下单归因快照（最近30天最后一次有效点击优先）
func (s *Service) ResolveOrderAffiliateSnapshot(userID uint, rawCode, rawVisitorKey string) (*uint, string, error) {
	code := affiliatedomain.NormalizeCode(rawCode)
	visitorKey := strings.TrimSpace(rawVisitorKey)
	if s.repo == nil {
		return nil, "", nil
	}

	setting, err := s.settings.GetAffiliateSetting()
	if err != nil {
		return nil, "", err
	}
	if !setting.Enabled {
		return nil, "", nil
	}

	if visitorKey != "" {
		profile, err := s.repo.GetLatestActiveProfileByVisitorKey(visitorKey, time.Now().Add(-affiliateAttributionWindow))
		if err != nil {
			return nil, "", err
		}
		if profile != nil {
			if userID > 0 && profile.UserID == userID {
				return nil, "", nil
			}
			profileID := profile.ID
			return &profileID, profile.AffiliateCode, nil
		}
	}

	if code == "" {
		return nil, "", nil
	}

	profile, err := s.repo.GetProfileByCode(code)
	if err != nil {
		return nil, "", err
	}
	if profile == nil || strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return nil, "", nil
	}
	if userID > 0 && profile.UserID == userID {
		return nil, "", nil
	}

	profileID := profile.ID
	return &profileID, profile.AffiliateCode, nil
}

// ResolveReferralCode 在注册时把推广码解析为可长期绑定的推广档案。
// programEnabled=false 表示推广功能关闭，调用方应忽略推广码；
// programEnabled=true 且 profileID=0 表示推广码无效或推广账号不可推广。
func (s *Service) ResolveReferralCode(rawCode string) (uint, string, bool, error) {
	code := affiliatedomain.NormalizeCode(rawCode)
	if s.repo == nil || s.settings == nil {
		return 0, code, true, nil
	}
	setting, err := s.settings.GetAffiliateSetting()
	if err != nil {
		return 0, code, false, err
	}
	if !setting.Enabled {
		return 0, code, false, nil
	}
	if code == "" {
		return 0, code, true, nil
	}
	profile, err := s.repo.GetProfileByCode(code)
	if err != nil {
		return 0, code, true, err
	}
	if profile == nil || strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return 0, code, true, nil
	}
	return profile.ID, profile.AffiliateCode, true, nil
}

// ResolveBoundAffiliate 返回用户注册时长期绑定的推广档案。
// 订单佣金只认这条绑定关系，不再按最近点击或下单时携带的推广码归因。
func (s *Service) ResolveBoundAffiliate(userID uint) (*uint, string, error) {
	if s.repo == nil || s.userRepo == nil || userID == 0 {
		return nil, "", nil
	}
	if s.settings != nil {
		setting, err := s.settings.GetAffiliateSetting()
		if err != nil {
			return nil, "", err
		}
		if !setting.Enabled {
			return nil, "", nil
		}
	}
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, "", err
	}
	if user == nil || user.ReferrerAffiliateProfileID == nil || *user.ReferrerAffiliateProfileID == 0 {
		return nil, "", nil
	}
	profile, err := s.repo.GetProfileByID(*user.ReferrerAffiliateProfileID)
	if err != nil {
		return nil, "", err
	}
	if profile == nil || strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return nil, "", nil
	}
	if profile.UserID == userID {
		return nil, "", nil
	}
	profileID := profile.ID
	return &profileID, profile.AffiliateCode, nil
}

// TrackClick 记录推广点击，并返回该推广码当前是否可用于归因。
//
// 返回值 valid 只表示“推广码有效且推广账号可推广”，不表示本次点击一定新建了记录：
// 同一访客在去重窗口内重复点击会返回 valid=true，但不会重复写入 affiliate_clicks。
func (s *Service) TrackClick(input TrackClickInput) (bool, error) {
	if s.repo == nil {
		return false, nil
	}
	code := affiliatedomain.NormalizeCode(input.AffiliateCode)
	if code == "" {
		return false, nil
	}
	setting, err := s.settings.GetAffiliateSetting()
	if err != nil {
		return false, err
	}
	if !setting.Enabled {
		return false, nil
	}
	profile, err := s.repo.GetProfileByCode(code)
	if err != nil {
		return false, err
	}
	if profile == nil || strings.TrimSpace(profile.Status) != constants.AffiliateProfileStatusActive {
		return false, nil
	}
	visitorKey := strings.TrimSpace(input.VisitorKey)
	landingPath := normalizeAffiliateLandingPath(input.LandingPath)
	clientIP := strings.TrimSpace(input.ClientIP)
	now := time.Now()
	rateSince := now.Add(-affiliateClickRateWindow)

	if clientIP != "" {
		count, err := s.repo.CountClicksByIPSince(clientIP, rateSince)
		if err != nil {
			return false, err
		}
		if count >= affiliateIPClickLimit {
			s.archiveRiskClick(profile, visitorKey, landingPath, input, clientIP, affiliatedomain.ClickStatusRateLimitedIP, rateSince, now)
			return true, nil
		}
	}
	if visitorKey != "" {
		duplicated, err := s.repo.HasRecentClick(profile.ID, visitorKey, landingPath, now.Add(-affiliateClickDedupeWindow))
		if err != nil {
			return false, err
		}
		if duplicated {
			s.archiveRiskClick(profile, visitorKey, landingPath, input, clientIP, affiliatedomain.ClickStatusDeduped, rateSince, now)
			return true, nil
		}
		count, err := s.repo.CountClicksByVisitorSince(visitorKey, rateSince)
		if err != nil {
			return false, err
		}
		if count >= affiliateVisitorClickLimit {
			s.archiveRiskClick(profile, visitorKey, landingPath, input, clientIP, affiliatedomain.ClickStatusRateLimitedVisitor, rateSince, now)
			return true, nil
		}
	}

	click := &affiliatedomain.Click{
		AffiliateProfileID: profile.ID,
		VisitorKey:         visitorKey,
		LandingPath:        landingPath,
		Referrer:           strings.TrimSpace(input.Referrer),
		ClientIP:           clientIP,
		UserAgent:          strings.TrimSpace(input.UserAgent),
		Status:             affiliatedomain.ClickStatusRecorded,
		CreatedAt:          now,
	}
	if err := s.repo.CreateClick(click); err != nil {
		return false, err
	}
	return true, nil
}

// archiveRiskClick 把去重或限流点击归档，便于后台排查刷量；同一访客同原因同路径每个窗口只留一条。
func (s *Service) archiveRiskClick(profile *affiliatedomain.Profile, visitorKey, landingPath string, input TrackClickInput, clientIP, status string, since, now time.Time) {
	if profile == nil || visitorKey == "" {
		return
	}
	archived, err := s.repo.HasRecentArchivedClick(profile.ID, visitorKey, landingPath, status, since)
	if err != nil || archived {
		return
	}
	_ = s.repo.CreateClick(&affiliatedomain.Click{
		AffiliateProfileID: profile.ID,
		VisitorKey:         visitorKey,
		LandingPath:        landingPath,
		Referrer:           strings.TrimSpace(input.Referrer),
		ClientIP:           clientIP,
		UserAgent:          strings.TrimSpace(input.UserAgent),
		Status:             status,
		RiskReason:         status,
		CreatedAt:          now,
	})
}

func normalizeAffiliateLandingPath(raw string) string {
	value := strings.TrimSpace(raw)
	if value == "" {
		return ""
	}
	if parsed, err := url.Parse(value); err == nil && parsed.Path != "" {
		value = parsed.Path
	}
	if idx := strings.IndexAny(value, "?#"); idx >= 0 {
		value = value[:idx]
	}
	if value == "" {
		return ""
	}
	cleaned := path.Clean("/" + strings.TrimPrefix(value, "/"))
	if cleaned == "." {
		cleaned = "/"
	}
	runes := []rune(cleaned)
	if len(runes) > 512 {
		runes = runes[:512]
	}
	return string(runes)
}
