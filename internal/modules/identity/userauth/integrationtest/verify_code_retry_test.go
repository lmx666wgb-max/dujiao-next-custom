package integrationtest

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	emailverificationdomain "github.com/dujiao-next/internal/modules/identity/emailverification/domain"
	emailverificationstore "github.com/dujiao-next/internal/modules/identity/emailverification/infrastructure/gormstore"
	externalidentitydomain "github.com/dujiao-next/internal/modules/identity/externalidentity/domain"
	externalidentitystore "github.com/dujiao-next/internal/modules/identity/externalidentity/infrastructure/gormstore"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	userstore "github.com/dujiao-next/internal/modules/identity/user/infrastructure/gormstore"
	userauthapp "github.com/dujiao-next/internal/modules/identity/userauth/application"
	userauthgormstore "github.com/dujiao-next/internal/modules/identity/userauth/infrastructure/gormstore"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	settingsstore "github.com/dujiao-next/internal/modules/settings/infrastructure/gormstore"
	"github.com/dujiao-next/internal/shared/mailbrand"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

type retryPreferenceSender struct {
	preferred []bool
	failErr   error
}

func (s *retryPreferenceSender) SendVerifyCode(toEmail, code, purpose, locale string, brand mailbrand.Brand) error {
	return s.SendVerifyCodeWithChannelPreference(toEmail, code, purpose, locale, brand, false)
}

func (s *retryPreferenceSender) SendVerifyCodeWithChannelPreference(toEmail, code, purpose, locale string, brand mailbrand.Brand, preferBackup bool) error {
	s.preferred = append(s.preferred, preferBackup)
	return s.failErr
}

func newVerifyCodeRetryAuthService(t *testing.T, sender userauthapp.VerificationEmailSender, retry config.VerifyCodeRetryConfig) (*userauthapp.Service, *gorm.DB) {
	t.Helper()
	dsn := fmt.Sprintf("file:user_auth_verify_retry_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&userdomain.User{}, &externalidentitydomain.Identity{}, &emailverificationdomain.Code{}, &settingsstore.SettingRecord{}); err != nil {
		t.Fatalf("auto migrate failed: %v", err)
	}
	cfg := &config.Config{
		App:     config.AppConfig{SecretKey: "test-app-secret-verify-retry"},
		UserJWT: config.JWTConfig{SecretKey: "user-jwt-verify-retry-secret", ExpireHours: 24},
		Email: config.EmailConfig{
			Enabled: false,
			VerifyCode: config.VerifyCodeConfig{
				ExpireMinutes: 10, SendIntervalSeconds: 60, MaxAttempts: 5, Length: 6,
			},
			VerifyCodeRetry: retry,
		},
	}
	settingSvc := settingsapp.NewService(settingsstore.New(db))
	svc := userauthapp.NewService(
		cfg,
		userstore.New(db),
		externalidentitystore.New(db),
		emailverificationstore.New(db),
		settingSvc,
		sender,
		nil,
	)
	svc.SetAuthUnitOfWork(userauthgormstore.New(db))
	return svc, db
}

func ageVerifyCodeSentAt(t *testing.T, db *gorm.DB, email, purpose string, age time.Duration) {
	t.Helper()
	if err := db.Model(&emailverificationdomain.Code{}).
		Where("email = ? AND purpose = ? AND deleted_at IS NULL", email, purpose).
		Update("sent_at", time.Now().Add(-age)).Error; err != nil {
		t.Fatalf("age verification code sent_at failed: %v", err)
	}
}

func TestSendVerifyCodeSwitchesChannelFromThirdAttemptAndResets(t *testing.T) {
	sender := &retryPreferenceSender{}
	svc, db := newVerifyCodeRetryAuthService(t, sender, config.VerifyCodeRetryConfig{
		Enabled: true, SwitchOnAttempt: 3, FailoverEnabled: true,
	})
	ctx := context.Background()
	email := "retry@qq.com"
	purpose := constants.VerifyPurposeRegister
	send := func() error {
		return svc.SendVerifyCode(ctx, email, purpose, constants.LocaleZhCN, "")
	}

	for i := 1; i <= 4; i++ {
		if err := send(); err != nil {
			t.Fatalf("send #%d failed: %v", i, err)
		}
		ageVerifyCodeSentAt(t, db, email, purpose, 2*time.Minute)
	}
	want := []bool{false, false, true, true}
	if fmt.Sprint(sender.preferred) != fmt.Sprint(want) {
		t.Fatalf("attempt preference = %v, want %v", sender.preferred, want)
	}

	// 验证成功后重置，下一次重新从第 1 次计数。
	repo := emailverificationstore.New(db)
	latest, err := repo.GetLatest(email, purpose)
	if err != nil || latest == nil {
		t.Fatalf("get latest code failed: latest=%v err=%v", latest, err)
	}
	verifiedAt := time.Now()
	if ok, err := repo.MarkVerified(latest.ID, verifiedAt); err != nil || !ok {
		t.Fatalf("mark verified failed: ok=%v err=%v", ok, err)
	}
	ageVerifyCodeSentAt(t, db, email, purpose, 2*time.Minute)
	if err := send(); err != nil {
		t.Fatalf("send after verify failed: %v", err)
	}
	if len(sender.preferred) != 5 || sender.preferred[4] {
		t.Fatalf("after verification should reset to main channel, got %v", sender.preferred)
	}

	// 验证码过期后重置。
	if err := db.Model(&emailverificationdomain.Code{}).
		Where("email = ? AND purpose = ? AND verified_at IS NULL AND deleted_at IS NULL", email, purpose).
		Updates(map[string]interface{}{
			"expires_at": time.Now().Add(-time.Minute),
			"sent_at":    time.Now().Add(-2 * time.Minute),
		}).Error; err != nil {
		t.Fatalf("expire active codes failed: %v", err)
	}
	if err := send(); err != nil {
		t.Fatalf("send after expiry failed: %v", err)
	}
	if len(sender.preferred) != 6 || sender.preferred[5] {
		t.Fatalf("after expiry should reset to main channel, got %v", sender.preferred)
	}
}

func TestSendVerifyCodeFailedSendDoesNotCountTowardSwitch(t *testing.T) {
	sender := &retryPreferenceSender{}
	svc, db := newVerifyCodeRetryAuthService(t, sender, config.VerifyCodeRetryConfig{
		Enabled: true, SwitchOnAttempt: 3, FailoverEnabled: true,
	})
	ctx := context.Background()
	email := "retry-fail@qq.com"
	purpose := constants.VerifyPurposeRegister
	send := func() error {
		return svc.SendVerifyCode(ctx, email, purpose, constants.LocaleZhCN, "")
	}

	if err := send(); err != nil {
		t.Fatalf("send #1 failed: %v", err)
	}
	ageVerifyCodeSentAt(t, db, email, purpose, 2*time.Minute)

	sender.failErr = errors.New("smtp unavailable")
	if err := send(); err == nil {
		t.Fatalf("send #2 was expected to fail")
	}
	sender.failErr = nil
	ageVerifyCodeSentAt(t, db, email, purpose, 2*time.Minute)

	// 第 2 次发送失败被删除，因此这次仍应是第 2 次、走主通道。
	if err := send(); err != nil {
		t.Fatalf("send #2 retry failed: %v", err)
	}
	ageVerifyCodeSentAt(t, db, email, purpose, 2*time.Minute)
	if err := send(); err != nil {
		t.Fatalf("send #3 failed: %v", err)
	}
	want := []bool{false, false, false, true}
	if fmt.Sprint(sender.preferred) != fmt.Sprint(want) {
		t.Fatalf("attempt preference = %v, want %v", sender.preferred, want)
	}
}

func TestSendVerifyCodeRetrySwitchDisabledAlwaysMainChannel(t *testing.T) {
	sender := &retryPreferenceSender{}
	svc, db := newVerifyCodeRetryAuthService(t, sender, config.VerifyCodeRetryConfig{
		Enabled: false, SwitchOnAttempt: 3, FailoverEnabled: true,
	})
	ctx := context.Background()
	email := "retry-disabled@qq.com"
	purpose := constants.VerifyPurposeRegister
	for i := 0; i < 4; i++ {
		if err := svc.SendVerifyCode(ctx, email, purpose, constants.LocaleZhCN, ""); err != nil {
			t.Fatalf("send #%d failed: %v", i+1, err)
		}
		ageVerifyCodeSentAt(t, db, email, purpose, 2*time.Minute)
	}
	for i, preferred := range sender.preferred {
		if preferred {
			t.Fatalf("retry switch disabled must not prefer backup on attempt %d", i+1)
		}
	}
}