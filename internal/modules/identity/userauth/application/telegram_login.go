package application

import (
	"context"
	"crypto/sha256"
	"errors"
	"strings"
	"time"

	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/constants"
	externalidentitydomain "github.com/dujiao-next/internal/modules/identity/externalidentity/domain"
	telegramauthapp "github.com/dujiao-next/internal/modules/identity/telegramauth/application"
	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"
	"github.com/dujiao-next/internal/shared/passwordpolicy"
	"github.com/dujiao-next/internal/telegramidentity"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// LoginWithTelegramInput Telegram 登录输入
type LoginWithTelegramInput struct {
	Payload telegramauthapp.LoginPayload
	Context context.Context
}

// LoginWithTelegramMiniAppInput Telegram Mini App 登录输入
type LoginWithTelegramMiniAppInput struct {
	InitData string
	Context  context.Context
}

// LoginWithTelegram Telegram 登录（已启用 2FA 的账号会返回挑战 token，不直接发 JWT）
func (s *Service) LoginWithTelegram(input LoginWithTelegramInput) (*UserLoginResult, error) {
	return s.LoginWithTelegramWithAffiliate(input, "")
}

// LoginWithTelegramWithAffiliate 在 Telegram 首次建号时绑定推广码。
func (s *Service) LoginWithTelegramWithAffiliate(input LoginWithTelegramInput, affiliateCode string) (*UserLoginResult, error) {
	if s.telegramAuthService == nil || s.userOAuthIdentityRepo == nil {
		return nil, telegramauthapp.ErrTelegramAuthConfigInvalid
	}
	ctx := input.Context
	if ctx == nil {
		ctx = context.Background()
	}
	verified, err := s.telegramAuthService.VerifyLogin(ctx, input.Payload)
	if err != nil {
		return nil, err
	}
	return s.loginVerifiedTelegram(verified, "", affiliateCode)
}

// LoginWithTelegramMiniApp Telegram Mini App 登录（已启用 2FA 的账号会返回挑战 token，不直接发 JWT）
func (s *Service) LoginWithTelegramMiniApp(input LoginWithTelegramMiniAppInput) (*UserLoginResult, error) {
	return s.LoginWithTelegramMiniAppWithAffiliate(input, "")
}

// LoginWithTelegramMiniAppWithAffiliate 在 Telegram Mini App 首次建号时绑定推广码。
func (s *Service) LoginWithTelegramMiniAppWithAffiliate(input LoginWithTelegramMiniAppInput, affiliateCode string) (*UserLoginResult, error) {
	if s.telegramAuthService == nil || s.userOAuthIdentityRepo == nil {
		return nil, telegramauthapp.ErrTelegramAuthConfigInvalid
	}
	ctx := input.Context
	if ctx == nil {
		ctx = context.Background()
	}
	verified, err := s.telegramAuthService.VerifyMiniAppInitData(ctx, input.InitData)
	if err != nil {
		return nil, err
	}
	return s.loginVerifiedTelegram(verified, "", affiliateCode)
}

// LoginVerifiedTelegram completes a login after a trusted Telegram verifier
// has authenticated and normalized the upstream identity.
func (s *Service) LoginVerifiedTelegram(verified *telegramauthapp.IdentityVerified) (*UserLoginResult, error) {
	return s.loginVerifiedTelegram(verified, "", "")
}

func (s *Service) loginVerifiedTelegram(verified *telegramauthapp.IdentityVerified, inviteCode, affiliateCode string) (*UserLoginResult, error) {
	identity, err := s.getTelegramIdentityByVerifiedID(verified)
	if err != nil {
		return nil, err
	}
	if identity == nil {
		// 新 Telegram 身份不再自动创建占位账号，必须先绑定真实安全邮箱。
		return s.telegramEmailBindRequiredResult(verified, affiliateCode)
	}
	user, err := s.getActiveUserByID(identity.UserID)
	if err != nil {
		return nil, err
	}
	identityChanged, err := s.canonicalizeTelegramProviderUserID(verified, identity)
	if err != nil {
		return nil, err
	}
	identityChanged = applyTelegramIdentity(verified, identity) || identityChanged
	if identityChanged {
		identity.UpdatedAt = time.Now()
		if err := s.userOAuthIdentityRepo.Update(identity); err != nil {
			return nil, err
		}
	}
	// 历史占位邮箱账号（含 Bot 渠道自动创建）也必须补全真实安全邮箱后才能登录。
	if telegramidentity.IsPlaceholderEmail(user.Email) {
		return s.telegramEmailBindRequiredResult(verified, affiliateCode)
	}
	return s.completeExternalLogin(user, constants.LoginLogSourceTelegram)
}

// TelegramEmailBindTicketTTL 是 Telegram 已验证身份等待绑定邮箱票据的有效期。
const TelegramEmailBindTicketTTL = 15 * time.Minute

const telegramEmailBindAudience = "telegram_email_bind"

type telegramEmailBindClaims struct {
	Telegram      *telegramauthapp.IdentityVerified `json:"telegram"`
	AffiliateCode string                            `json:"affiliate_code,omitempty"`
	jwt.RegisteredClaims
}

func (s *Service) telegramEmailBindKey() []byte {
	sum := sha256.Sum256([]byte("dujiao-telegram-email-bind:" + s.cfg.UserJWT.SecretKey))
	return sum[:]
}

func (s *Service) telegramEmailBindRequiredResult(verified *telegramauthapp.IdentityVerified, affiliateCode string) (*UserLoginResult, error) {
	if verified == nil {
		return nil, telegramauthapp.ErrTelegramAuthPayloadInvalid
	}
	now := time.Now()
	claims := telegramEmailBindClaims{
		Telegram:      verified,
		AffiliateCode: strings.TrimSpace(affiliateCode),
		RegisteredClaims: jwt.RegisteredClaims{
			Audience:  jwt.ClaimStrings{telegramEmailBindAudience},
			ExpiresAt: jwt.NewNumericDate(now.Add(TelegramEmailBindTicketTTL)),
			IssuedAt:  jwt.NewNumericDate(now),
		},
	}
	ticket, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(s.telegramEmailBindKey())
	if err != nil {
		return nil, err
	}
	return &UserLoginResult{EmailBindRequired: true, EmailBindTicket: ticket}, nil
}

func (s *Service) parseTelegramEmailBindTicket(ticket string) (*telegramEmailBindClaims, error) {
	claims := &telegramEmailBindClaims{}
	parser := jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithAudience(telegramEmailBindAudience),
		jwt.WithExpirationRequired(),
	)
	parsed, err := parser.ParseWithClaims(strings.TrimSpace(ticket), claims, func(*jwt.Token) (interface{}, error) {
		return s.telegramEmailBindKey(), nil
	})
	if err != nil || !parsed.Valid || claims.Telegram == nil {
		return nil, ErrEmailBindTicketInvalid
	}
	return claims, nil
}

// CompleteTelegramEmailBindInput Telegram 绑定邮箱并完成登录的输入。
type CompleteTelegramEmailBindInput struct {
	Ticket     string
	Email      string
	Password   string
	Code       string
	InviteCode string
}

// CompleteTelegramEmailBind 校验邮箱安全白名单、密码与验证码，将当前 Telegram 绑定到邮箱账号并登录。
// 新邮箱创建账号；已有邮箱在原密码校验通过后绑定到老账号；历史占位账号存在订单/资产时拒绝自动合并。
func (s *Service) CompleteTelegramEmailBind(ctx context.Context, input CompleteTelegramEmailBindInput) (*UserLoginResult, error) {
	if s.userOAuthIdentityRepo == nil {
		return nil, telegramauthapp.ErrTelegramAuthConfigInvalid
	}
	if ctx == nil {
		ctx = context.Background()
	}
	claims, err := s.parseTelegramEmailBindTicket(input.Ticket)
	if err != nil {
		return nil, err
	}
	verified := claims.Telegram

	// 重复提交/并发完成时，若 Telegram 已绑定真实邮箱账号，直接完成该账号登录。
	occupied, err := s.getTelegramIdentityByVerifiedID(verified)
	if err != nil {
		return nil, err
	}
	if occupied != nil {
		boundUser, getErr := s.userRepo.GetByID(occupied.UserID)
		if getErr != nil {
			return nil, getErr
		}
		if boundUser != nil && !telegramidentity.IsPlaceholderEmail(boundUser.Email) {
			if strings.ToLower(strings.TrimSpace(boundUser.Status)) != constants.UserStatusActive {
				return nil, ErrUserDisabled
			}
			return s.completeExternalLogin(boundUser, constants.LoginLogSourceTelegram)
		}
	}

	normalized, err := s.checkUserSuppliedEmailAllowed(input.Email)
	if err != nil {
		return nil, err
	}
	password := input.Password
	policy, err := s.loadRegistrationPolicy(input.InviteCode)
	if err != nil {
		return nil, err
	}
	if err := settingsapp.CheckRegistrationEmailDomainAllowed(normalized, policy.EmailDomain); err != nil {
		return nil, err
	}

	emailVerificationEnabled := true
	if s.settingService != nil {
		emailVerificationEnabled, err = s.settingService.GetEmailVerificationEnabled(true)
		if err != nil {
			return nil, err
		}
	}

	existing, err := s.userRepo.GetByEmail(normalized)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return s.completeTelegramBindToExistingUser(ctx, existing, verified, normalized, password, input.Code, emailVerificationEnabled)
	}
	return s.completeTelegramBindToNewEmail(ctx, claims, verified, normalized, password, input.Code, policy, emailVerificationEnabled)
}

// findTelegramPlaceholderAccount 找到当前 Telegram 身份对应的历史占位账号（兼容 OIDC 旧 subject 邮箱）。
func (s *Service) findTelegramPlaceholderAccount(verified *telegramauthapp.IdentityVerified) (*userdomain.User, error) {
	occupied, err := s.getTelegramIdentityByVerifiedID(verified)
	if err != nil {
		return nil, err
	}
	if occupied != nil {
		boundUser, err := s.userRepo.GetByID(occupied.UserID)
		if err != nil {
			return nil, err
		}
		if boundUser != nil && telegramidentity.IsPlaceholderEmail(boundUser.Email) {
			return boundUser, nil
		}
		return nil, nil
	}
	placeholderUser, err := s.userRepo.GetByEmail(telegramidentity.BuildPlaceholderEmail(verified.ProviderUserID))
	if err != nil {
		return nil, err
	}
	if placeholderUser != nil && telegramidentity.IsPlaceholderEmail(placeholderUser.Email) {
		return placeholderUser, nil
	}
	return nil, nil
}

func (s *Service) completeTelegramBindToExistingUser(
	ctx context.Context,
	existing *userdomain.User,
	verified *telegramauthapp.IdentityVerified,
	email, password, code string,
	emailVerificationEnabled bool,
) (*UserLoginResult, error) {
	if strings.ToLower(strings.TrimSpace(existing.Status)) != constants.UserStatusActive {
		return nil, ErrUserDisabled
	}
	if existing.PasswordSetupRequired || strings.TrimSpace(existing.PasswordHash) == "" {
		return nil, ErrTelegramBindPasswordUnavailable
	}
	if err := bcrypt.CompareHashAndPassword([]byte(existing.PasswordHash), []byte(password)); err != nil {
		return nil, ErrTelegramBindPasswordInvalid
	}
	currentTG, err := s.userOAuthIdentityRepo.GetByUserProvider(existing.ID, verified.Provider)
	if err != nil {
		return nil, err
	}
	if currentTG != nil && !telegramProviderUserIDMatchesVerified(currentTG.ProviderUserID, verified) {
		return nil, ErrTelegramEmailBoundOther
	}

	// 历史占位账号中有资产时，禁止静默合并到别的老账号。
	placeholderUser, err := s.findTelegramPlaceholderAccount(verified)
	if err != nil {
		return nil, err
	}
	if placeholderUser != nil && placeholderUser.ID != existing.ID && s.placeholderAccountGuard != nil {
		hasAssets, guardErr := s.placeholderAccountGuard.HasOrdersOrAssets(placeholderUser.ID)
		if guardErr != nil {
			return nil, guardErr
		}
		if hasAssets {
			return nil, ErrTelegramPlaceholderHasAssets
		}
	}

	if emailVerificationEnabled {
		if _, err := s.verifyCode(email, constants.VerifyPurposeTelegramBind, code); err != nil {
			return nil, err
		}
	}

	if _, _, _, err := s.bindTelegramIdentityToUser(existing, verified); err != nil {
		if errors.Is(err, ErrUserOAuthAlreadyBound) || errors.Is(err, ErrUserOAuthIdentityExists) {
			return nil, ErrTelegramEmailBoundOther
		}
		return nil, err
	}
	return s.completeExternalLogin(existing, constants.LoginLogSourceTelegram)
}

func (s *Service) completeTelegramBindToNewEmail(
	ctx context.Context,
	claims *telegramEmailBindClaims,
	verified *telegramauthapp.IdentityVerified,
	email, password, code string,
	policy registrationPolicy,
	emailVerificationEnabled bool,
) (*UserLoginResult, error) {
	placeholderUser, err := s.findTelegramPlaceholderAccount(verified)
	if err != nil {
		return nil, err
	}

	// 历史占位账号补全真实邮箱时，保留原账号与历史订单/资产，不另建新账号。
	if placeholderUser != nil {
		if strings.ToLower(strings.TrimSpace(placeholderUser.Status)) != constants.UserStatusActive {
			return nil, ErrUserDisabled
		}
		if err := passwordpolicy.Validate(s.cfg.Security.PasswordPolicy.ValidationPolicy(), password); err != nil {
			return nil, err
		}
		if emailVerificationEnabled {
			if _, err := s.verifyCode(email, constants.VerifyPurposeTelegramBind, code); err != nil {
				return nil, err
			}
		}
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		now := time.Now()
		placeholderUser.Email = email
		placeholderUser.PasswordHash = string(hashedPassword)
		placeholderUser.PasswordSetupRequired = false
		placeholderUser.EmailVerifiedAt = &now
		placeholderUser.UpdatedAt = now
		if err := s.userRepo.Update(placeholderUser); err != nil {
			return nil, err
		}
		if occupied, err := s.getTelegramIdentityByVerifiedID(verified); err != nil {
			return nil, err
		} else if occupied == nil {
			identity := &externalidentitydomain.Identity{
				UserID:         placeholderUser.ID,
				Provider:       verified.Provider,
				ProviderUserID: verified.ProviderUserID,
				Username:       verified.Username,
				AvatarURL:      verified.AvatarURL,
				AuthAt:         &verified.AuthAt,
				CreatedAt:      now,
				UpdatedAt:      now,
			}
			if err := s.userOAuthIdentityRepo.Create(identity); err != nil {
				if existingIdentity, getErr := s.getTelegramIdentityByVerifiedID(verified); getErr != nil || existingIdentity == nil {
					return nil, err
				}
			}
		}
		_ = cache.SetUserAuthState(context.Background(), cache.BuildUserAuthState(placeholderUser))
		return s.completeExternalLogin(placeholderUser, constants.LoginLogSourceTelegram)
	}

	if !policy.Enabled {
		return nil, ErrRegistrationDisabled
	}
	if err := s.precheckInviteCode(policy); err != nil {
		return nil, err
	}
	if err := passwordpolicy.Validate(s.cfg.Security.PasswordPolicy.ValidationPolicy(), password); err != nil {
		return nil, err
	}
	if emailVerificationEnabled {
		if _, err := s.verifyCode(email, constants.VerifyPurposeTelegramBind, code); err != nil {
			return nil, err
		}
	}

	referrerProfileID, referrerCode, err := s.resolveAffiliateReferral(claims.AffiliateCode)
	if err != nil {
		return nil, err
	}
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user := &userdomain.User{
		Email:           email,
		PasswordHash:    string(hashedPassword),
		DisplayName:     userdomain.SanitizeDisplayName(telegramidentity.ResolveDisplayName(verified.ProviderUserID, verified.Username, verified.FirstName, verified.LastName)),
		Status:          constants.UserStatusActive,
		EmailVerifiedAt: &now,
		CreatedAt:       now,
		UpdatedAt:       now,
	}
	if referrerProfileID != nil {
		user.ReferrerAffiliateProfileID = referrerProfileID
		user.ReferrerAffiliateCode = referrerCode
		user.ReferrerBoundAt = &now
	}
	if err := s.createUserInTransaction(ctx, user, policy); err != nil {
		return nil, err
	}
	if s.memberLevelSvc != nil {
		_ = s.memberLevelSvc.AssignDefaultLevel(user.ID)
		if refreshed, getErr := s.userRepo.GetByID(user.ID); getErr == nil && refreshed != nil {
			user.MemberLevelID = refreshed.MemberLevelID
		}
	}
	identity := &externalidentitydomain.Identity{
		UserID:         user.ID,
		Provider:       verified.Provider,
		ProviderUserID: verified.ProviderUserID,
		Username:       verified.Username,
		AvatarURL:      verified.AvatarURL,
		AuthAt:         &verified.AuthAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
	if err := s.userOAuthIdentityRepo.Create(identity); err != nil {
		return nil, err
	}
	return s.completeExternalLogin(user, constants.LoginLogSourceTelegram)
}
