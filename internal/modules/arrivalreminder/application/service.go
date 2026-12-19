package application

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/dujiao-next/internal/logger"
	"github.com/dujiao-next/internal/modules/arrivalreminder/contract"
	"github.com/dujiao-next/internal/modules/arrivalreminder/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
)

var (
	ErrProductNotFound       = errors.New("arrival reminder product not found")
	ErrProductInStock        = errors.New("arrival reminder product already in stock")
	ErrEmailMissing          = errors.New("arrival reminder user email missing")
	ErrInvalidInput          = errors.New("arrival reminder invalid input")
	ErrInvalidEmail          = errors.New("arrival reminder invalid email")
	ErrEmailDomainNotAllowed = errors.New("arrival reminder email domain not allowed")
)

const (
	defaultLocale       = "zh-CN"
	pendingCheckEvery   = 5 * time.Minute
	pendingProcessLimit = 200
)

type Options struct {
	Repository contract.Repository
	Products   contract.ProductReader
	Emails     contract.EmailSender
	Brand      contract.BrandReader
	Now        func() time.Time
	// ValidateEmail 可选的安全邮箱策略校验（由设置模块注入）。
	ValidateEmail func(email string) error
}

type Service struct {
	repository    contract.Repository
	products      contract.ProductReader
	emails        contract.EmailSender
	brand         contract.BrandReader
	now           func() time.Time
	validateEmail func(email string) error
}

func New(options Options) *Service {
	now := options.Now
	if now == nil {
		now = time.Now
	}
	return &Service{
		repository:    options.Repository,
		products:      options.Products,
		emails:        options.Emails,
		brand:         options.Brand,
		now:           now,
		validateEmail: options.ValidateEmail,
	}
}

// Enable 开启到货提醒。已在售的商品不创建订阅，避免用户误以为成功后还会收到补货邮件。
func (s *Service) Enable(ctx context.Context, userID, productID uint, email, locale string) error {
	if s == nil || s.repository == nil || userID == 0 || productID == 0 {
		return ErrInvalidInput
	}
	email = strings.ToLower(strings.TrimSpace(email))
	if _, err := mail.ParseAddress(email); err != nil {
		return ErrEmailMissing
	}
	if s.validateEmail != nil {
		if err := s.validateEmail(email); err != nil {
			switch {
			case errors.Is(err, settingsapp.ErrInvalidEmail):
				return ErrInvalidEmail
			case errors.Is(err, settingsapp.ErrEmailDomainNotAllowed):
				return ErrEmailDomainNotAllowed
			default:
				return err
			}
		}
	}
	if s.products == nil {
		return errors.New("arrival reminder product reader is nil")
	}
	availability, err := s.products.GetAvailability(ctx, productID)
	if err != nil {
		return err
	}
	if !availability.Active {
		return ErrProductNotFound
	}
	if availability.InStock {
		return ErrProductInStock
	}
	return s.repository.UpsertActive(ctx, userID, productID, email, normalizeLocale(locale))
}

func (s *Service) Disable(ctx context.Context, userID, productID uint) error {
	if s == nil || s.repository == nil || userID == 0 || productID == 0 {
		return ErrInvalidInput
	}
	return s.repository.Disable(ctx, userID, productID)
}

func (s *Service) ListSubscribedProductIDs(ctx context.Context, userID uint, productIDs []uint) ([]uint, error) {
	if s == nil || s.repository == nil || userID == 0 {
		return []uint{}, nil
	}
	return s.repository.ListSubscribedProductIDs(ctx, userID, productIDs)
}

// Process 巡检待通知订阅：商品恢复到有库存后发送一次邮件，成功后转为 notified。
func (s *Service) Process(ctx context.Context) error {
	if s == nil || s.repository == nil || s.products == nil || s.emails == nil {
		return nil
	}
	now := s.now()
	items, err := s.repository.ListPending(ctx, now.Add(-pendingCheckEvery), pendingProcessLimit)
	if err != nil {
		return err
	}
	for _, reminder := range items {
		if err := ctx.Err(); err != nil {
			return err
		}
		if strings.TrimSpace(reminder.Email) == "" {
			_ = s.repository.MarkChecked(ctx, reminder.ID, now)
			continue
		}
		availability, err := s.products.GetAvailability(ctx, reminder.ProductID)
		if err != nil {
			logger.Warnw("arrival_reminder_product_check_failed", "reminder_id", reminder.ID, "product_id", reminder.ProductID, "error", err)
			_ = s.repository.MarkChecked(ctx, reminder.ID, now)
			continue
		}
		if !availability.Active || !availability.InStock {
			_ = s.repository.MarkChecked(ctx, reminder.ID, now)
			continue
		}
		subject, body := s.buildEmail(reminder, availability)
		if err := s.emails.SendCustomEmail(reminder.Email, subject, body); err != nil {
			logger.Warnw("arrival_reminder_email_failed", "reminder_id", reminder.ID, "product_id", reminder.ProductID, "error", err)
			_ = s.repository.MarkChecked(ctx, reminder.ID, now)
			continue
		}
		if err := s.repository.MarkNotified(ctx, reminder.ID, now); err != nil {
			logger.Warnw("arrival_reminder_mark_notified_failed", "reminder_id", reminder.ID, "error", err)
		}
	}
	return nil
}

func (s *Service) buildEmail(reminder domain.Reminder, product contract.ProductAvailability) (string, string) {
	locale := normalizeLocale(reminder.Locale)
	title := pickTitle(product.Title, locale, product.ID)
	siteName, siteURL := s.resolveBrand()
	productURL := ""
	if siteURL != "" && product.Slug != "" {
		productURL = strings.TrimRight(siteURL, "/") + "/products/" + product.Slug
	}

	switch locale {
	case "en-US":
		subject := fmt.Sprintf("Back in stock: %s", title)
		body := fmt.Sprintf("The item you were waiting for, %s, is back in stock.", title)
		if productURL != "" {
			body += "\n\nBuy now: " + productURL
		}
		body += fmt.Sprintf("\n\nYou're receiving this because you enabled a restock alert on %s. This alert is sent only once.", siteName)
		return subject, body
	case "zh-TW":
		subject := fmt.Sprintf("補貨通知：%s", title)
		body := fmt.Sprintf("你關注的商品「%s」已經補貨，現在可以購買。", title)
		if productURL != "" {
			body += "\n\n立即查看：" + productURL
		}
		body += fmt.Sprintf("\n\n你收到這封郵件，是因為你在 %s 開啟了該商品的到貨提醒。補貨提醒只發送一次。", siteName)
		return subject, body
	default:
		subject := fmt.Sprintf("补货通知：%s", title)
		body := fmt.Sprintf("你关注的商品「%s」已经补货，现在可以购买。", title)
		if productURL != "" {
			body += "\n\n立即查看：" + productURL
		}
		body += fmt.Sprintf("\n\n你收到这封邮件，是因为你在 %s 开启了该商品的到货提醒。补货提醒只发送一次。", siteName)
		return subject, body
	}
}

func (s *Service) resolveBrand() (string, string) {
	if s.brand == nil {
		return "喵喵小店", ""
	}
	siteName, siteURL, err := s.brand.GetBrand()
	if err != nil {
		logger.Warnw("arrival_reminder_brand_read_failed", "error", err)
	}
	siteName = strings.TrimSpace(siteName)
	if siteName == "" {
		siteName = "喵喵小店"
	}
	return siteName, strings.TrimRight(strings.TrimSpace(siteURL), "/")
}

func normalizeLocale(raw string) string {
	lower := strings.ToLower(strings.TrimSpace(raw))
	switch {
	case strings.HasPrefix(lower, "en"):
		return "en-US"
	case strings.Contains(lower, "tw"), strings.Contains(lower, "hant"), strings.Contains(lower, "hk"):
		return "zh-TW"
	default:
		return defaultLocale
	}
}

func pickTitle(titles map[string]string, locale string, productID uint) string {
	if len(titles) > 0 {
		if title := strings.TrimSpace(titles[locale]); title != "" {
			return title
		}
		language := strings.Split(locale, "-")[0]
		for key, value := range titles {
			if strings.HasPrefix(strings.ToLower(key), strings.ToLower(language)) && strings.TrimSpace(value) != "" {
				return strings.TrimSpace(value)
			}
		}
		for _, fallback := range []string{"zh-CN", "zh-TW", "en-US"} {
			if title := strings.TrimSpace(titles[fallback]); title != "" {
				return title
			}
		}
		for _, value := range titles {
			if title := strings.TrimSpace(value); title != "" {
				return title
			}
		}
	}
	return fmt.Sprintf("商品 #%d", productID)
}
