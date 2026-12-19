package integrationtest

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/dujiao-next/internal/constants"
	emailverificationdomain "github.com/dujiao-next/internal/modules/identity/emailverification/domain"
	externalidentitydomain "github.com/dujiao-next/internal/modules/identity/externalidentity/domain"
	telegramauthapp "github.com/dujiao-next/internal/modules/identity/telegramauth/application"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userauthapp "github.com/dujiao-next/internal/modules/identity/userauth/application"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	"github.com/dujiao-next/internal/telegramidentity"

	"golang.org/x/crypto/bcrypt"
)

type telegramPlaceholderGuardStub struct {
	blocked map[uint]bool
}

func (s telegramPlaceholderGuardStub) HasOrdersOrAssets(userID uint) (bool, error) {
	return s.blocked[userID], nil
}

func verifiedTelegramIdentityForBind(id string) *telegramauthapp.IdentityVerified {
	return &telegramauthapp.IdentityVerified{
		Provider:       constants.UserOAuthProviderTelegram,
		ProviderUserID: id,
		Username:       "tg_bind_" + id,
		AuthAt:         time.Now(),
	}
}

func emailverificationCodeForBind(email, code string, now time.Time) *emailverificationdomain.Code {
	return &emailverificationdomain.Code{
		Email:     email,
		Purpose:   constants.VerifyPurposeTelegramBind,
		Code:      code,
		ExpiresAt: now.Add(10 * time.Minute),
		SentAt:    now,
		CreatedAt: now,
	}
}

func TestCompleteTelegramEmailBindCreatesNewEmailUser(t *testing.T) {
	svc, settings, db := setupTelegramOAuthTestService(t)
	if _, err := settings.Update(constants.SettingKeyRegistrationConfig, map[string]interface{}{
		constants.SettingFieldEmailVerificationEnabled: false,
	}); err != nil {
		t.Fatalf("disable email verification failed: %v", err)
	}

	res, err := svc.LoginVerifiedTelegram(verifiedTelegramIdentityForBind("80001"))
	if err != nil || res == nil || !res.EmailBindRequired || res.EmailBindTicket == "" || res.Token != "" {
		t.Fatalf("expected email bind ticket, got %+v err=%v", res, err)
	}

	ticket := res.EmailBindTicket
	if _, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   ticket + "x",
		Email:    "bind-new@qq.com",
		Password: "Secret123",
	}); !errors.Is(err, userauthapp.ErrEmailBindTicketInvalid) {
		t.Fatalf("tampered ticket: want ErrEmailBindTicketInvalid, got %v", err)
	}
	if _, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   ticket,
		Email:    "bind-new@outlook.com",
		Password: "Secret123",
	}); !errors.Is(err, settingsapp.ErrEmailDomainNotAllowed) {
		t.Fatalf("non-whitelisted email: want ErrEmailDomainNotAllowed, got %v", err)
	}
	if _, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   ticket,
		Email:    "telegram_other@login.local",
		Password: "Secret123",
	}); !errors.Is(err, userauthapp.ErrInvalidEmail) {
		t.Fatalf("placeholder email: want ErrInvalidEmail, got %v", err)
	}

	done, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   ticket,
		Email:    "bind-new@qq.com",
		Password: "Secret123",
	})
	if err != nil || done == nil || done.User == nil || done.Token == "" {
		t.Fatalf("complete bind: %+v err=%v", done, err)
	}
	if done.User.Email != "bind-new@qq.com" || done.User.PasswordHash == "" {
		t.Fatalf("unexpected bound user: %+v", done.User)
	}
	var identity externalidentitydomain.Identity
	if err := db.Where("provider = ? AND provider_user_id = ?", constants.UserOAuthProviderTelegram, "80001").First(&identity).Error; err != nil {
		t.Fatalf("load identity failed: %v", err)
	}
	if identity.UserID != done.User.ID {
		t.Fatalf("identity user id = %d, want %d", identity.UserID, done.User.ID)
	}

	// 重复提交同一票据应幂等返回已绑定账号登录；后续 Telegram 登录直接成功。
	replay, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   ticket,
		Email:    "bind-new@qq.com",
		Password: "Secret123",
	})
	if err != nil || replay == nil || replay.User == nil || replay.User.ID != done.User.ID || replay.Token == "" {
		t.Fatalf("idempotent bind replay: %+v err=%v", replay, err)
	}
	again, err := svc.LoginVerifiedTelegram(verifiedTelegramIdentityForBind("80001"))
	if err != nil || again == nil || again.EmailBindRequired || again.Token == "" || again.User == nil || again.User.ID != done.User.ID {
		t.Fatalf("subsequent telegram login should succeed directly, got %+v err=%v", again, err)
	}
}

func TestCompleteTelegramEmailBindExistingEmailRequiresPasswordAndCode(t *testing.T) {
	svc, _, db := setupTelegramOAuthTestService(t)
	now := time.Now()
	hash, err := bcrypt.GenerateFromPassword([]byte("OldSecret123"), bcrypt.DefaultCost)
	if err != nil {
		t.Fatalf("hash password failed: %v", err)
	}
	oldUser := &userdomain.User{
		Email:           "old-buyer@163.com",
		PasswordHash:    string(hash),
		DisplayName:     "Old Buyer",
		Status:          constants.UserStatusActive,
		EmailVerifiedAt: &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := db.Create(oldUser).Error; err != nil {
		t.Fatalf("create old user failed: %v", err)
	}

	res, err := svc.LoginVerifiedTelegram(verifiedTelegramIdentityForBind("80002"))
	if err != nil || res == nil || !res.EmailBindRequired || res.EmailBindTicket == "" {
		t.Fatalf("expected email bind ticket, got %+v err=%v", res, err)
	}
	ticket := res.EmailBindTicket
	if _, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   ticket,
		Email:    oldUser.Email,
		Password: "WrongSecret123",
		Code:     "123456",
	}); !errors.Is(err, userauthapp.ErrTelegramBindPasswordInvalid) {
		t.Fatalf("wrong password: want ErrTelegramBindPasswordInvalid, got %v", err)
	}
	if _, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   ticket,
		Email:    oldUser.Email,
		Password: "OldSecret123",
	}); err == nil {
		t.Fatalf("missing verification code should fail when email verification is enabled")
	}

	if err := db.Create(emailverificationCodeForBind(oldUser.Email, "654321", now)).Error; err != nil {
		t.Fatalf("create verify code failed: %v", err)
	}
	done, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   ticket,
		Email:    oldUser.Email,
		Password: "OldSecret123",
		Code:     "654321",
	})
	if err != nil || done == nil || done.User == nil || done.User.ID != oldUser.ID || done.Token == "" {
		t.Fatalf("bind existing user: %+v err=%v", done, err)
	}
	var identity externalidentitydomain.Identity
	if err := db.Where("provider = ? AND provider_user_id = ?", constants.UserOAuthProviderTelegram, "80002").First(&identity).Error; err != nil {
		t.Fatalf("load identity failed: %v", err)
	}
	if identity.UserID != oldUser.ID {
		t.Fatalf("identity user id = %d, want %d", identity.UserID, oldUser.ID)
	}
}

func TestCompleteTelegramEmailBindRejectsUnavailableAndOccupiedOldAccounts(t *testing.T) {
	svc, settings, db := setupTelegramOAuthTestService(t)
	if _, err := settings.Update(constants.SettingKeyRegistrationConfig, map[string]interface{}{
		constants.SettingFieldEmailVerificationEnabled: false,
	}); err != nil {
		t.Fatalf("disable email verification failed: %v", err)
	}
	now := time.Now()
	hash, _ := bcrypt.GenerateFromPassword([]byte("OldSecret123"), bcrypt.DefaultCost)

	googleOnly := &userdomain.User{
		Email:                 "google-only@gmail.com",
		PasswordHash:          "",
		PasswordSetupRequired: true,
		DisplayName:           "Google Only",
		Status:                constants.UserStatusActive,
		EmailVerifiedAt:       &now,
		CreatedAt:             now,
		UpdatedAt:             now,
	}
	if err := db.Create(googleOnly).Error; err != nil {
		t.Fatalf("create google-only user failed: %v", err)
	}
	res1, err := svc.LoginVerifiedTelegram(verifiedTelegramIdentityForBind("80003"))
	if err != nil || res1 == nil || res1.EmailBindTicket == "" {
		t.Fatalf("ticket failed: %v", err)
	}
	if _, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   res1.EmailBindTicket,
		Email:    googleOnly.Email,
		Password: "Secret123",
	}); !errors.Is(err, userauthapp.ErrTelegramBindPasswordUnavailable) {
		t.Fatalf("google-only account: want ErrTelegramBindPasswordUnavailable, got %v", err)
	}

	boundOther := &userdomain.User{
		Email:           "bound-other@qq.com",
		PasswordHash:    string(hash),
		DisplayName:     "Bound Other",
		Status:          constants.UserStatusActive,
		EmailVerifiedAt: &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := db.Create(boundOther).Error; err != nil {
		t.Fatalf("create bound other failed: %v", err)
	}
	if err := db.Create(&externalidentitydomain.Identity{
		UserID:         boundOther.ID,
		Provider:       constants.UserOAuthProviderTelegram,
		ProviderUserID: "89999",
		Username:       "other_tg",
		CreatedAt:      now,
		UpdatedAt:      now,
	}).Error; err != nil {
		t.Fatalf("create other identity failed: %v", err)
	}
	res2, err := svc.LoginVerifiedTelegram(verifiedTelegramIdentityForBind("80004"))
	if err != nil || res2 == nil || res2.EmailBindTicket == "" {
		t.Fatalf("ticket failed: %v", err)
	}
	if _, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   res2.EmailBindTicket,
		Email:    boundOther.Email,
		Password: "OldSecret123",
	}); !errors.Is(err, userauthapp.ErrTelegramEmailBoundOther) {
		t.Fatalf("email already bound to other telegram: want ErrTelegramEmailBoundOther, got %v", err)
	}
}

func TestCompleteTelegramEmailBindPlaceholderKeepsAccountOrMigratesIdentity(t *testing.T) {
	svc, settings, db := setupTelegramOAuthTestService(t)
	if _, err := settings.Update(constants.SettingKeyRegistrationConfig, map[string]interface{}{
		constants.SettingFieldEmailVerificationEnabled: false,
	}); err != nil {
		t.Fatalf("disable email verification failed: %v", err)
	}
	now := time.Now()
	hash, _ := bcrypt.GenerateFromPassword([]byte("OldSecret123"), bcrypt.DefaultCost)

	// 1) 历史占位账号补全新邮箱：保留原账号 ID。
	placeholder := &userdomain.User{
		Email:                 telegramidentity.BuildPlaceholderEmail("80010"),
		PasswordHash:          "telegram-auto",
		PasswordSetupRequired: true,
		DisplayName:           "Placeholder",
		Status:                constants.UserStatusActive,
		CreatedAt:             now,
		UpdatedAt:             now,
	}
	if err := db.Create(placeholder).Error; err != nil {
		t.Fatalf("create placeholder failed: %v", err)
	}
	if err := db.Create(&externalidentitydomain.Identity{
		UserID:         placeholder.ID,
		Provider:       constants.UserOAuthProviderTelegram,
		ProviderUserID: "80010",
		Username:       "old_placeholder",
		CreatedAt:      now,
		UpdatedAt:      now,
	}).Error; err != nil {
		t.Fatalf("create placeholder identity failed: %v", err)
	}
	res, err := svc.LoginVerifiedTelegram(verifiedTelegramIdentityForBind("80010"))
	if err != nil || res == nil || !res.EmailBindRequired || res.EmailBindTicket == "" {
		t.Fatalf("placeholder login should require bind, got %+v err=%v", res, err)
	}
	done, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   res.EmailBindTicket,
		Email:    "completed@qq.com",
		Password: "Secret123",
	})
	if err != nil || done == nil || done.User == nil {
		t.Fatalf("complete placeholder bind: %+v err=%v", done, err)
	}
	if done.User.ID != placeholder.ID || done.User.Email != "completed@qq.com" {
		t.Fatalf("placeholder account should be retained, got %+v", done.User)
	}
	var count int64
	db.Model(&externalidentitydomain.Identity{}).Where("provider = ? AND provider_user_id = ?", constants.UserOAuthProviderTelegram, "80010").Count(&count)
	if count != 1 {
		t.Fatalf("placeholder identity should be updated in place, count=%d", count)
	}

	// 2) 历史占位账号有资产时，不允许自动合并到已有老账号。
	placeholder2 := &userdomain.User{
		Email:                 telegramidentity.BuildPlaceholderEmail("80011"),
		PasswordHash:          "telegram-auto",
		PasswordSetupRequired: true,
		DisplayName:           "Placeholder Assets",
		Status:                constants.UserStatusActive,
		CreatedAt:             now,
		UpdatedAt:             now,
	}
	if err := db.Create(placeholder2).Error; err != nil {
		t.Fatalf("create placeholder2 failed: %v", err)
	}
	if err := db.Create(&externalidentitydomain.Identity{
		UserID:         placeholder2.ID,
		Provider:       constants.UserOAuthProviderTelegram,
		ProviderUserID: "80011",
		Username:       "old_placeholder_assets",
		CreatedAt:      now,
		UpdatedAt:      now,
	}).Error; err != nil {
		t.Fatalf("create placeholder2 identity failed: %v", err)
	}
	existing := &userdomain.User{
		Email:           "merge-target@qq.com",
		PasswordHash:    string(hash),
		DisplayName:     "Merge Target",
		Status:          constants.UserStatusActive,
		EmailVerifiedAt: &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if err := db.Create(existing).Error; err != nil {
		t.Fatalf("create existing failed: %v", err)
	}
	svc.SetTelegramPlaceholderAccountGuard(telegramPlaceholderGuardStub{blocked: map[uint]bool{placeholder2.ID: true}})
	res2, err := svc.LoginVerifiedTelegram(verifiedTelegramIdentityForBind("80011"))
	if err != nil || res2 == nil || res2.EmailBindTicket == "" {
		t.Fatalf("placeholder2 login should require bind, got %+v err=%v", res2, err)
	}
	if _, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   res2.EmailBindTicket,
		Email:    existing.Email,
		Password: "OldSecret123",
	}); !errors.Is(err, userauthapp.ErrTelegramPlaceholderHasAssets) {
		t.Fatalf("placeholder with assets: want ErrTelegramPlaceholderHasAssets, got %v", err)
	}
	var identity externalidentitydomain.Identity
	if err := db.Where("provider = ? AND provider_user_id = ?", constants.UserOAuthProviderTelegram, "80011").First(&identity).Error; err != nil {
		t.Fatalf("load identity failed: %v", err)
	}
	if identity.UserID != placeholder2.ID {
		t.Fatalf("blocked merge must keep identity on placeholder, got user %d", identity.UserID)
	}

	// 3) 无资产时允许迁移到已有老邮箱账号。
	svc.SetTelegramPlaceholderAccountGuard(telegramPlaceholderGuardStub{blocked: nil})
	done2, err := svc.CompleteTelegramEmailBind(context.Background(), userauthapp.CompleteTelegramEmailBindInput{
		Ticket:   res2.EmailBindTicket,
		Email:    existing.Email,
		Password: "OldSecret123",
	})
	if err != nil || done2 == nil || done2.User == nil || done2.User.ID != existing.ID {
		t.Fatalf("bind placeholder without assets to existing: %+v err=%v", done2, err)
	}
	if err := db.Where("provider = ? AND provider_user_id = ?", constants.UserOAuthProviderTelegram, "80011").First(&identity).Error; err != nil {
		t.Fatalf("reload identity failed: %v", err)
	}
	if identity.UserID != existing.ID {
		t.Fatalf("identity should migrate to existing user %d, got %d", existing.ID, identity.UserID)
	}
}
