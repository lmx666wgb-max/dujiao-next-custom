package emailverificationstore

import (
	"fmt"
	"testing"
	"time"

	emailverificationdomain "github.com/dujiao-next/internal/modules/identity/emailverification/domain"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	dsn := fmt.Sprintf("file:email_verification_%d?mode=memory&cache=shared", time.Now().UnixNano())
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&emailverificationdomain.Code{}); err != nil {
		t.Fatalf("migrate verification code failed: %v", err)
	}
	return New(db)
}

func TestStoreCountActiveAttemptsResetsOnVerifyOrExpire(t *testing.T) {
	store := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Millisecond)
	email := "retry@qq.com"
	purpose := "register"

	create := func(code string, sentAt, expiresAt time.Time) *emailverificationdomain.Code {
		record := &emailverificationdomain.Code{
			Email: email, Purpose: purpose, Code: code,
			ExpiresAt: expiresAt, SentAt: sentAt, CreatedAt: sentAt,
		}
		if err := store.Create(record); err != nil {
			t.Fatalf("create code failed: %v", err)
		}
		return record
	}

	first := create("111111", now.Add(-2*time.Minute), now.Add(8*time.Minute))
	second := create("222222", now.Add(-time.Minute), now.Add(8*time.Minute))
	count, err := store.CountActiveAttempts(email, purpose, now)
	if err != nil || count != 2 {
		t.Fatalf("expected 2 active attempts, got count=%d err=%v", count, err)
	}

	// 其他用途、其他邮箱不计入。
	other := &emailverificationdomain.Code{
		Email: email, Purpose: "reset", Code: "333333",
		ExpiresAt: now.Add(8 * time.Minute), SentAt: now, CreatedAt: now,
	}
	if err := store.Create(other); err != nil {
		t.Fatalf("create other purpose failed: %v", err)
	}
	otherEmail := &emailverificationdomain.Code{
		Email: "other@qq.com", Purpose: purpose, Code: "444444",
		ExpiresAt: now.Add(8 * time.Minute), SentAt: now, CreatedAt: now,
	}
	if err := store.Create(otherEmail); err != nil {
		t.Fatalf("create other email failed: %v", err)
	}
	count, err = store.CountActiveAttempts(email, purpose, now)
	if err != nil || count != 2 {
		t.Fatalf("other email/purpose must not count, got count=%d err=%v", count, err)
	}

	// 软删除的记录不计入。
	if err := store.Delete(first.ID); err != nil {
		t.Fatalf("delete code failed: %v", err)
	}
	count, err = store.CountActiveAttempts(email, purpose, now)
	if err != nil || count != 1 {
		t.Fatalf("deleted code should not count, got count=%d err=%v", count, err)
	}

	// 验证成功后，只有验证时间之后发送的新验证码才计入。
	verifiedAt := now.Add(30 * time.Second)
	if ok, err := store.MarkVerified(second.ID, verifiedAt); err != nil || !ok {
		t.Fatalf("mark verified failed: ok=%v err=%v", ok, err)
	}
	count, err = store.CountActiveAttempts(email, purpose, verifiedAt)
	if err != nil || count != 0 {
		t.Fatalf("verified flow should reset attempts, got count=%d err=%v", count, err)
	}
	third := create("555555", verifiedAt.Add(time.Second), verifiedAt.Add(9*time.Minute))
	count, err = store.CountActiveAttempts(email, purpose, verifiedAt.Add(2*time.Second))
	if err != nil || count != 1 {
		t.Fatalf("new attempt after verification should count, got count=%d err=%v", count, err)
	}

	// 过期记录不计入。
	if err := store.db.Model(&emailverificationdomain.Code{}).Where("id = ?", third.ID).
		Update("expires_at", verifiedAt.Add(-time.Minute)).Error; err != nil {
		t.Fatalf("expire code failed: %v", err)
	}
	count, err = store.CountActiveAttempts(email, purpose, verifiedAt.Add(2*time.Second))
	if err != nil || count != 0 {
		t.Fatalf("expired code should reset attempts, got count=%d err=%v", count, err)
	}
}

func TestStoreCountActiveAttemptsKeepsSequenceWhileLatestCodeIsActive(t *testing.T) {
	store := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Millisecond)
	email := "retry-sequence@qq.com"
	purpose := "register"

	for i := 0; i < 3; i++ {
		record := &emailverificationdomain.Code{
			Email: email, Purpose: purpose, Code: fmt.Sprintf("11111%d", i),
			SentAt:    now.Add(-time.Duration(3-i) * time.Minute),
			ExpiresAt: now.Add(-time.Duration(2-i) * time.Minute), // 前两次已过期，第三次仍有效
			CreatedAt: now.Add(-time.Duration(3-i) * time.Minute),
		}
		if i == 2 {
			record.ExpiresAt = now.Add(5 * time.Minute)
		}
		if err := store.Create(record); err != nil {
			t.Fatalf("create code failed: %v", err)
		}
	}

	count, err := store.CountActiveAttempts(email, purpose, now)
	if err != nil || count != 3 {
		t.Fatalf("active latest code must keep full sequence count, got count=%d err=%v", count, err)
	}

	// 最新一封也过期后，整轮重置。
	if err := store.db.Model(&emailverificationdomain.Code{}).
		Where("email = ? AND purpose = ?", email, purpose).
		Update("expires_at", now.Add(-time.Second)).Error; err != nil {
		t.Fatalf("expire all codes failed: %v", err)
	}
	count, err = store.CountActiveAttempts(email, purpose, now)
	if err != nil || count != 0 {
		t.Fatalf("all expired should reset sequence, got count=%d err=%v", count, err)
	}
}

func TestStoreReturnsLatestActiveCodeAndPersistsAttempts(t *testing.T) {
	store := newTestStore(t)
	now := time.Now().UTC().Truncate(time.Millisecond)
	older := &emailverificationdomain.Code{
		Email: "buyer@example.com", Purpose: "login", Code: "111111",
		ExpiresAt: now.Add(time.Minute), SentAt: now.Add(-time.Minute), CreatedAt: now.Add(-time.Minute),
	}
	latest := &emailverificationdomain.Code{
		Email: "buyer@example.com", Purpose: "login", Code: "222222",
		ExpiresAt: now.Add(time.Minute), SentAt: now, CreatedAt: now,
	}
	deletedAt := now.Add(time.Second)
	deleted := &emailverificationdomain.Code{
		Email: "buyer@example.com", Purpose: "login", Code: "333333",
		ExpiresAt: now.Add(time.Minute), SentAt: now.Add(time.Minute), CreatedAt: now.Add(time.Minute), DeletedAt: &deletedAt,
	}
	for _, code := range []*emailverificationdomain.Code{older, latest, deleted} {
		if err := store.Create(code); err != nil {
			t.Fatalf("create verification code failed: %v", err)
		}
	}

	got, err := store.GetLatest("buyer@example.com", "login")
	if err != nil {
		t.Fatalf("get latest verification code failed: %v", err)
	}
	if got == nil || got.ID != latest.ID {
		t.Fatalf("unexpected latest verification code: %#v", got)
	}
	if ok, err := store.ReserveAttempt(got.ID, 1); err != nil || !ok {
		t.Fatalf("reserve attempt failed: ok=%v err=%v", ok, err)
	}
	if ok, err := store.ReserveAttempt(got.ID, 1); err != nil || ok {
		t.Fatalf("reserve attempt beyond max must fail: ok=%v err=%v", ok, err)
	}
	verifiedAt := now.Add(2 * time.Second)
	if ok, err := store.MarkVerified(got.ID, verifiedAt); err != nil || !ok {
		t.Fatalf("mark verified failed: ok=%v err=%v", ok, err)
	}
	if ok, err := store.MarkVerified(got.ID, verifiedAt); err != nil || ok {
		t.Fatalf("verified code must not be marked twice: ok=%v err=%v", ok, err)
	}
	refreshed, err := store.GetLatest("buyer@example.com", "login")
	if err != nil {
		t.Fatalf("reload verification code failed: %v", err)
	}
	if refreshed.AttemptCount != 1 || refreshed.VerifiedAt == nil || !refreshed.VerifiedAt.Equal(verifiedAt) {
		t.Fatalf("verification state was not persisted: %#v", refreshed)
	}
}
