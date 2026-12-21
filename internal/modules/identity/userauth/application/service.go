package application

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"github.com/dujiao-next/internal/telegramidentity"
	"math/big"
	"net/mail"
	"strings"
	"time"

	usercontract "github.com/dujiao-next/internal/modules/identity/user/contract"
	"github.com/dujiao-next/internal/shared/passwordpolicy"

	userdomain "github.com/dujiao-next/internal/modules/identity/user/domain"

	telegramauthapp "github.com/dujiao-next/internal/modules/identity/telegramauth/application"
	settingsapp "github.com/dujiao-next/internal/modules/settings/application"

	"github.com/dujiao-next/internal/cache"
	"github.com/dujiao-next/internal/config"
	"github.com/dujiao-next/internal/constants"
	"github.com/dujiao-next/internal/logger"
	emailverificationcontract "github.com/dujiao-next/internal/modules/identity/emailverification/contract"
	emailverificationdomain "github.com/dujiao-next/internal/modules/identity/emailverification/domain"
	externalidentitycontract "github.com/dujiao-next/internal/modules/identity/externalidentity/contract"
	googleauthapp "github.com/dujiao-next/internal/modules/identity/googleauth/application"
	"github.com/dujiao-next/internal/modules/identity/jwttoken"
	"github.com/dujiao-next/internal/modules/identity/userauth/challenge"
	"github.com/dujiao-next/internal/shared/mailbrand"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// Service 用户认证服务
type Service struct {
	cfg                     *config.Config
	userRepo                usercontract.Store
	userOAuthIdentityRepo   externalidentitycontract.Store
	codeRepo                emailverificationcontract.Store
	settingService          *settingsapp.Service
	emailService            VerificationEmailSender
	emailBrandResolver      mailbrand.Resolver
	telegramAuthService     *telegramauthapp.Service
	googleAuthService       *googleauthapp.Service
	googleRedirectStore     GoogleRedirectStore
	memberLevelSvc          MemberLevelAssigner
	affiliateAutoOpener     AffiliateProfileAutoOpener
	affiliateReferral       AffiliateReferralResolver
	authUnitOfWork          AuthUnitOfWork
	inviteCodes             InviteCodeChecker
	placeholderAccountGuard TelegramPlaceholderAccountGuard
}

// TelegramPlaceholderAccountGuard 判断历史 Telegram 占位账号是否存在订单或资产。
type TelegramPlaceholderAccountGuard interface {
	HasOrdersOrAssets(userID uint) (bool, error)
}

// SetTelegramPlaceholderAccountGuard 注入占位账号资产检查端口。
func (s *Service) SetTelegramPlaceholderAccountGuard(guard TelegramPlaceholderAccountGuard) {
	s.placeholderAccountGuard = guard
}

type MemberLevelAssigner interface {
	AssignDefaultLevel(userID uint) error
}

// AffiliateProfileAutoOpener 在登录/注册成功后按站点设置自动开通推广档案。
// 使用接口注入，避免身份模块直接依赖推广模块的具体实现。
type AffiliateProfileAutoOpener interface {
	EnsureDefaultProfile(userID uint) error
}

// AffiliateReferralResolver 在注册时解析推广码并返回可长期绑定的推广档案。
// programEnabled=false 表示推广功能关闭，此时忽略推广码；programEnabled=true
// 且 profileID=0 表示推广码无效。
type AffiliateReferralResolver interface {
	ResolveReferralCode(rawCode string) (profileID uint, normalizedCode string, programEnabled bool, err error)
}

// SetAffiliateReferralResolver 设置注册推广码解析器。
func (s *Service) SetAffiliateReferralResolver(resolver AffiliateReferralResolver) {
	s.affiliateReferral = resolver
}

// SetMemberLevelService 设置会员等级服务
func (s *Service) SetMemberLevelService(svc MemberLevelAssigner) {
	s.memberLevelSvc = svc
}

// SetAffiliateAutoOpener 设置推广档案自动开通服务。
func (s *Service) SetAffiliateAutoOpener(opener AffiliateProfileAutoOpener) {
	s.affiliateAutoOpener = opener
}

func (s *Service) ensureDefaultAffiliateProfile(userID uint) {
	if s.affiliateAutoOpener == nil || userID == 0 {
		return
	}
	if err := s.affiliateAutoOpener.EnsureDefaultProfile(userID); err != nil {
		logger.Warnw("affiliate_default_profile_open_failed", "user_id", userID, "error", err)
	}
}

// resolveAffiliateReferral 在注册时解析推广码。推广功能关闭时忽略推广码；
// 推广功能开启但码无效时拒绝注册，避免用户误以为已经绑定成功。
func (s *Service) resolveAffiliateReferral(rawCode string) (*uint, string, error) {
	code := strings.TrimSpace(rawCode)
	if code == "" {
		return nil, "", nil
	}
	// 未注入解析器时，生产环境属于装配错误；直接拒绝，不能静默丢绑定。
	if s.affiliateReferral == nil {
		logger.Warnw("affiliate_referral_resolver_missing", "affiliate_code", code)
		return nil, "", ErrAffiliateCodeInvalid
	}
	profileID, normalizedCode, programEnabled, err := s.affiliateReferral.ResolveReferralCode(code)
	if err != nil {
		return nil, "", err
	}
	if !programEnabled {
		return nil, "", nil
	}
	if profileID == 0 {
		return nil, "", ErrAffiliateCodeInvalid
	}
	if strings.TrimSpace(normalizedCode) == "" {
		normalizedCode = code
	}
	id := profileID
	return &id, normalizedCode, nil
}

// SetGoogleAuthService injects the runtime-configurable Google credential verifier.
func (s *Service) SetGoogleAuthService(service *googleauthapp.Service) {
	s.googleAuthService = service
}

// SetGoogleRedirectStore injects the Redis-backed single-use state store used
// only by the redirect UX. Popup Google login remains independent of Redis.
func (s *Service) SetGoogleRedirectStore(store GoogleRedirectStore) {
	s.googleRedirectStore = store
}

// SetAuthUnitOfWork injects the transaction boundary shared by user accounts
// and external identities.
func (s *Service) SetAuthUnitOfWork(unitOfWork AuthUnitOfWork) {
	s.authUnitOfWork = unitOfWork
}

// SetEmailBrandResolver enables request-scoped storefront branding for
// verification emails.
func (s *Service) SetEmailBrandResolver(resolver mailbrand.Resolver) {
	s.emailBrandResolver = resolver
}

// NewService 创建用户认证服务
func NewService(
	cfg *config.Config,
	userRepo usercontract.Store,
	userOAuthIdentityRepo externalidentitycontract.Store,
	codeRepo emailverificationcontract.Store,
	settingService *settingsapp.Service,
	emailService VerificationEmailSender,
	telegramAuthService *telegramauthapp.Service,
) *Service {
	return &Service{
		cfg:                   cfg,
		userRepo:              userRepo,
		userOAuthIdentityRepo: userOAuthIdentityRepo,
		codeRepo:              codeRepo,
		settingService:        settingService,
		emailService:          emailService,
		telegramAuthService:   telegramAuthService,
	}
}

// UserJWTClaims 用户 JWT 声明
type UserJWTClaims struct {
	UserID       uint   `json:"user_id"`
	Email        string `json:"email"`
	TokenVersion uint64 `json:"token_version"`
	Typ          string `json:"typ,omitempty"`
	// ResellerID 签发时所在的分销站点（主站为 0）。令牌只在同一站点有效，
	// 防止分销商在自己的域名上截获的令牌被拿到主站或其他分销站使用。
	ResellerID uint `json:"rid,omitempty"`
	jwt.RegisteredClaims
}

// BindUserTokenTenant 将访问令牌绑定到签发请求所在的分销站点；主站（resellerID=0）原样返回。
func (s *Service) BindUserTokenTenant(tokenString string, resellerID uint) (string, error) {
	if resellerID == 0 || tokenString == "" {
		return tokenString, nil
	}
	claims, err := s.ParseUserJWT(tokenString)
	if err != nil {
		return "", err
	}
	claims.ResellerID = resellerID
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(s.cfg.UserJWT.SecretKey))
}

// UserChallengeClaims 用户 2FA 挑战 token claims
//
// 注：Typ 字段同时占用与 UserJWTClaims 兼容的 typ 键，写入 "2fa_challenge"，
// 防止挑战 token 在被错误地解析为 UserJWTClaims 时通过中间件的 typ 校验。
type UserChallengeClaims struct {
	UserID      uint   `json:"user_id"`
	JTI         string `json:"jti"`
	Purpose     string `json:"purpose"`
	RememberMe  bool   `json:"remember_me"`
	LoginSource string `json:"login_source,omitempty"`
	Typ         string `json:"typ"`
	jwt.RegisteredClaims
}

// UserLoginResult 用户登录第一步结果
type UserLoginResult struct {
	RequiresTOTP       bool
	User               *userdomain.User
	Token              string
	ExpiresAt          time.Time
	ChallengeToken     string
	ChallengeJTI       string
	ChallengeExpiresAt time.Time
	// InviteRequired 表示第三方身份已验证但需补填邀请码才能建号，InviteTicket 用于提交补全。
	InviteRequired bool
	InviteTicket   string
	// EmailBindRequired 表示 Telegram 身份已验证但尚未绑定真实安全邮箱，EmailBindTicket 用于提交绑定。
	EmailBindRequired bool
	EmailBindTicket   string
}

const (
	// EmailChangeModeBindOnly 表示仅需校验新邮箱验证码（用于 Telegram 虚拟邮箱账号）
	EmailChangeModeBindOnly = "bind_only"
	// EmailChangeModeChangeWithOldAndNew 表示需要旧邮箱 + 新邮箱双验证码
	EmailChangeModeChangeWithOldAndNew = "change_with_old_and_new"
	// PasswordChangeModeSetWithoutOld 表示首次设置密码，不需要旧密码
	PasswordChangeModeSetWithoutOld = "set_without_old"
	// PasswordChangeModeChangeWithOld 表示修改密码，需要旧密码
	PasswordChangeModeChangeWithOld = "change_with_old"
)

// GenerateUserJWT 生成用户 JWT Token
func (s *Service) GenerateUserJWT(user *userdomain.User, expireHours int) (string, time.Time, error) {
	resolvedHours := expireHours
	if resolvedHours <= 0 {
		resolvedHours = resolveUserJWTExpireHours(s.cfg.UserJWT)
	}
	expiresAt := time.Now().Add(time.Duration(resolvedHours) * time.Hour)
	claims := UserJWTClaims{
		UserID:       user.ID,
		Email:        user.Email,
		TokenVersion: user.TokenVersion,
		Typ:          jwttoken.TypeAccess,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString([]byte(s.cfg.UserJWT.SecretKey))
	if err != nil {
		return "", time.Time{}, err
	}
	return tokenString, expiresAt, nil
}

// ParseUserJWT 解析用户 JWT Token
func (s *Service) ParseUserJWT(tokenString string) (*UserJWTClaims, error) {
	parser := jwttoken.NewHS256Parser()
	claims := &UserJWTClaims{}
	token, err := parser.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.UserJWT.SecretKey), nil
	})
	if err != nil {
		return nil, err
	}
	if claims, ok := token.Claims.(*UserJWTClaims); ok && token.Valid {
		return claims, nil
	}
	return nil, errors.New("无效的 token")
}

// SendVerifyCode 发送邮箱验证码；inviteCode 仅在注册用途且开启邀请注册时校验（不核销）。
func (s *Service) SendVerifyCode(ctx context.Context, email, purpose, locale, inviteCode string) error {
	if s.emailService == nil {
		return ErrEmailServiceNotConfigured
	}
	normalized, err := normalizeEmail(email)
	if err != nil {
		return err
	}
	purpose = strings.ToLower(strings.TrimSpace(purpose))
	if !isVerifyPurposeSupported(purpose) {
		return ErrInvalidVerifyPurpose
	}

	if purpose == constants.VerifyPurposeRegister {
		policy, err := s.loadRegistrationPolicy(inviteCode)
		if err != nil {
			return err
		}
		// 邀请注册模式下先校验邀请码，避免公开的发信接口被用来向任意邮箱发送注册邮件。
		if err := s.precheckInviteCode(policy); err != nil {
			return err
		}
		normalized, err = s.checkUserSuppliedEmailAllowed(email)
		if err != nil {
			return err
		}
		exist, err := s.userRepo.GetByEmail(normalized)
		if err != nil {
			return err
		}
		if exist != nil {
			return ErrEmailExists
		}
	}

	if purpose == constants.VerifyPurposeReset {
		user, err := s.userRepo.GetByEmail(normalized)
		if err != nil {
			return err
		}
		if user == nil {
			return ErrNotFound
		}
		if strings.TrimSpace(user.Locale) != "" {
			locale = user.Locale
		}
	}

	if purpose == constants.VerifyPurposeTelegramBind {
		// 公开发信入口也必须遵守 Telegram 开关，不能只在登录或绑定时校验。
		setting, err := s.settingService.GetTelegramAuthSetting(s.cfg.TelegramAuth)
		if err != nil {
			return err
		}
		if !setting.Enabled {
			return telegramauthapp.ErrTelegramAuthDisabled
		}
		normalized, err = s.checkUserSuppliedEmailAllowed(email)
		if err != nil {
			return err
		}
		user, err := s.userRepo.GetByEmail(normalized)
		if err != nil {
			return err
		}
		if user == nil {
			registrationEnabled, err := s.settingService.GetRegistrationEnabled(true)
			if err != nil {
				return err
			}
			if !registrationEnabled {
				return ErrRegistrationDisabled
			}
		} else if strings.TrimSpace(user.Locale) != "" {
			locale = user.Locale
		}
	}

	return s.sendVerifyCode(ctx, normalized, purpose, locale)
}

// Register 用户注册
func (s *Service) Register(email, password, code, inviteCode string, agreementAccepted bool, emailVerificationEnabled bool) (*userdomain.User, string, time.Time, error) {
	return s.register(email, password, code, inviteCode, "", agreementAccepted, emailVerificationEnabled)
}

// RegisterWithAffiliate 用户注册，并绑定推广链接带来的推广码。
// 推广码只在注册时生效；已登录老用户不会补绑。
func (s *Service) RegisterWithAffiliate(email, password, code, inviteCode, affiliateCode string, agreementAccepted bool, emailVerificationEnabled bool) (*userdomain.User, string, time.Time, error) {
	return s.register(email, password, code, inviteCode, affiliateCode, agreementAccepted, emailVerificationEnabled)
}

func (s *Service) register(email, password, code, inviteCode, affiliateCode string, agreementAccepted bool, emailVerificationEnabled bool) (*userdomain.User, string, time.Time, error) {
	if !agreementAccepted {
		return nil, "", time.Time{}, ErrAgreementRequired
	}
	normalized, err := normalizeUserSuppliedEmail(email)
	if err != nil {
		return nil, "", time.Time{}, err
	}
	policy, err := s.loadRegistrationPolicy(inviteCode)
	if err != nil {
		return nil, "", time.Time{}, err
	}
	if err := s.precheckInviteCode(policy); err != nil {
		return nil, "", time.Time{}, err
	}
	if err := settingsapp.CheckRegistrationEmailDomainAllowed(normalized, policy.EmailDomain); err != nil {
		return nil, "", time.Time{}, err
	}
	if err := passwordpolicy.Validate(s.cfg.Security.PasswordPolicy.ValidationPolicy(), password); err != nil {
		return nil, "", time.Time{}, err
	}

	exist, err := s.userRepo.GetByEmail(normalized)
	if err != nil {
		return nil, "", time.Time{}, err
	}
	if exist != nil {
		return nil, "", time.Time{}, ErrEmailExists
	}

	referrerProfileID, referrerCode, err := s.resolveAffiliateReferral(affiliateCode)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	if emailVerificationEnabled {
		if _, err := s.verifyCode(normalized, constants.VerifyPurposeRegister, code); err != nil {
			return nil, "", time.Time{}, err
		}
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	now := time.Now()
	nickname := resolveNicknameFromEmail(normalized)
	user := &userdomain.User{
		Email:           normalized,
		PasswordHash:    string(hashedPassword),
		DisplayName:     nickname,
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

	if err := s.createUserInTransaction(context.Background(), user, policy); err != nil {
		return nil, "", time.Time{}, err
	}

	token, expiresAt, err := s.GenerateUserJWT(user, 0)
	if err != nil {
		return nil, "", time.Time{}, err
	}

	user.LastLoginAt = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, "", time.Time{}, err
	}
	_ = cache.SetUserAuthState(context.Background(), cache.BuildUserAuthState(user))

	// 分配默认会员等级（必须在最后一次 Update 之后，避免被覆盖）
	if s.memberLevelSvc != nil {
		_ = s.memberLevelSvc.AssignDefaultLevel(user.ID)
	}
	s.ensureDefaultAffiliateProfile(user.ID)

	return user, token, expiresAt, nil
}

// LoginStep1 用户密码登录第一步：校验密码，根据是否启用 2FA 返回 challenge token 或正式 JWT。
func (s *Service) LoginStep1(email, password string, rememberMe bool) (*UserLoginResult, error) {
	normalized, err := normalizeEmail(email)
	if err != nil {
		return nil, err
	}
	user, err := s.userRepo.GetByEmail(normalized)
	if err != nil {
		return nil, err
	}
	if user == nil {
		_ = bcrypt.CompareHashAndPassword([]byte("$2a$10$dummyhashtopreventtimingattacksxxxxxxxxxxxxxxxxxx"), []byte(password))
		return nil, ErrInvalidCredentials
	}
	if strings.ToLower(user.Status) != constants.UserStatusActive {
		return nil, ErrUserDisabled
	}
	if user.EmailVerifiedAt == nil {
		return nil, ErrEmailNotVerified
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, ErrInvalidCredentials
	}

	if user.TOTPEnabledAt != nil {
		challenge, jti, expiresAt, err := s.IssueUserChallengeToken(user.ID, rememberMe)
		if err != nil {
			return nil, err
		}
		return &UserLoginResult{
			RequiresTOTP:       true,
			User:               user,
			ChallengeToken:     challenge,
			ChallengeJTI:       jti,
			ChallengeExpiresAt: expiresAt,
		}, nil
	}

	expireHours := resolveUserJWTExpireHours(s.cfg.UserJWT)
	if rememberMe {
		expireHours = resolveRememberMeExpireHours(s.cfg.UserJWT)
	}
	token, expiresAt, err := s.GenerateUserJWT(user, expireHours)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user.LastLoginAt = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	_ = cache.SetUserAuthState(context.Background(), cache.BuildUserAuthState(user))
	s.ensureDefaultAffiliateProfile(user.ID)

	return &UserLoginResult{
		RequiresTOTP: false,
		User:         user,
		Token:        token,
		ExpiresAt:    expiresAt,
	}, nil
}

// IssueUserChallengeToken 签发用户 2FA 挑战 token
func (s *Service) IssueUserChallengeToken(userID uint, rememberMe bool) (token, jti string, expiresAt time.Time, err error) {
	return s.IssueUserChallengeTokenForSource(userID, rememberMe, constants.LoginLogSourceWeb)
}

// IssueUserChallengeTokenForSource signs a 2FA challenge while retaining the
// original login provider for the completion audit log.
func (s *Service) IssueUserChallengeTokenForSource(userID uint, rememberMe bool, loginSource string) (token, jti string, expiresAt time.Time, err error) {
	jti = uuid.NewString()
	expiresAt = time.Now().Add(challenge.TTL)
	claims := UserChallengeClaims{
		UserID:      userID,
		JTI:         jti,
		Purpose:     challenge.PurposeTwoFactor,
		RememberMe:  rememberMe,
		LoginSource: normalizeLoginSource(loginSource),
		Typ:         jwttoken.TypeTwoFactorChallenge,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			ID:        jti,
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString([]byte(s.cfg.UserJWT.SecretKey))
	if err != nil {
		return "", "", time.Time{}, err
	}
	return signed, jti, expiresAt, nil
}

func normalizeLoginSource(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case constants.LoginLogSourceGoogle:
		return constants.LoginLogSourceGoogle
	case constants.LoginLogSourceTelegram:
		return constants.LoginLogSourceTelegram
	default:
		return constants.LoginLogSourceWeb
	}
}

// ParseUserChallengeToken 解析并校验用户挑战 token
func (s *Service) ParseUserChallengeToken(tokenString string) (*UserChallengeClaims, error) {
	parser := jwttoken.NewHS256Parser()
	tok, err := parser.ParseWithClaims(tokenString, &UserChallengeClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.cfg.UserJWT.SecretKey), nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := tok.Claims.(*UserChallengeClaims)
	if !ok || !tok.Valid {
		return nil, errors.New("invalid challenge token")
	}
	if claims.Purpose != challenge.PurposeTwoFactor || claims.Typ != jwttoken.TypeTwoFactorChallenge {
		return nil, errors.New("invalid challenge purpose")
	}
	return claims, nil
}

// CompleteLoginAfter2FA 用户 2FA 验证通过后完成登录：发正式 JWT、更新 last_login
func (s *Service) CompleteLoginAfter2FA(userID uint, rememberMe bool) (*UserLoginResult, error) {
	user, err := s.userRepo.GetByID(userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, ErrNotFound
	}
	expireHours := resolveUserJWTExpireHours(s.cfg.UserJWT)
	if rememberMe {
		expireHours = resolveRememberMeExpireHours(s.cfg.UserJWT)
	}
	token, expiresAt, err := s.GenerateUserJWT(user, expireHours)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	user.LastLoginAt = &now
	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	_ = cache.SetUserAuthState(context.Background(), cache.BuildUserAuthState(user))
	s.ensureDefaultAffiliateProfile(user.ID)
	return &UserLoginResult{RequiresTOTP: false, User: user, Token: token, ExpiresAt: expiresAt}, nil
}

func (s *Service) verifyCode(email, purpose, code string) (*emailverificationdomain.Code, error) {
	record, err := s.codeRepo.GetLatest(email, purpose)
	if err != nil {
		return nil, err
	}
	if record == nil {
		return nil, ErrVerifyCodeInvalid
	}
	if record.VerifiedAt != nil {
		return nil, ErrVerifyCodeInvalid
	}

	now := time.Now()
	if record.ExpiresAt.Before(now) {
		return nil, ErrVerifyCodeExpired
	}

	// 先原子占用一次尝试机会再比对：并发猜测请求无法共享同一个"剩余次数"。
	reserved, err := s.codeRepo.ReserveAttempt(record.ID, resolveMaxAttempts(s.cfg.Email.VerifyCode))
	if err != nil {
		return nil, err
	}
	if !reserved {
		return nil, ErrVerifyCodeAttemptsExceeded
	}

	if subtle.ConstantTimeCompare([]byte(strings.TrimSpace(record.Code)), []byte(strings.TrimSpace(code))) != 1 {
		return nil, ErrVerifyCodeInvalid
	}

	marked, err := s.codeRepo.MarkVerified(record.ID, now)
	if err != nil {
		return nil, err
	}
	if !marked {
		return nil, ErrVerifyCodeInvalid
	}
	return record, nil
}

func (s *Service) sendVerifyCode(ctx context.Context, email, purpose, locale string) error {
	latest, err := s.codeRepo.GetLatest(email, purpose)
	if err != nil {
		return err
	}
	now := time.Now()
	if latest != nil {
		interval := time.Duration(resolveSendIntervalSeconds(s.cfg.Email.VerifyCode)) * time.Second
		if !latest.SentAt.IsZero() && now.Sub(latest.SentAt) < interval {
			return ErrVerifyCodeTooFrequent
		}
	}

	preferBackup := s.shouldPreferBackupVerifyChannel(email, purpose, now)

	code, err := randomNumericCode(resolveCodeLength(s.cfg.Email.VerifyCode))
	if err != nil {
		return err
	}
	brand := mailbrand.Brand{}
	if s.emailBrandResolver != nil {
		brand, err = s.emailBrandResolver.ResolveEmailBrand(ctx, mailbrand.Scope{})
		if err != nil {
			return err
		}
	}

	record := &emailverificationdomain.Code{
		Email:     email,
		Purpose:   strings.ToLower(purpose),
		Code:      code,
		ExpiresAt: now.Add(time.Duration(resolveExpireMinutes(s.cfg.Email.VerifyCode)) * time.Minute),
		SentAt:    now,
		CreatedAt: now,
	}
	// 先落库再发信：落库即占用发送间隔，挡住连续重复请求。
	// shortcut: 查最新记录与落库之间仍有空窗，并发请求可各发一封；出现邮件轰炸再加 Redis SETNX(email+purpose) 锁。
	if err := s.codeRepo.Create(record); err != nil {
		return err
	}
	var sendErr error
	if sender, ok := s.emailService.(VerificationEmailChannelPreferenceSender); ok {
		sendErr = sender.SendVerifyCodeWithChannelPreference(email, code, purpose, locale, brand, preferBackup)
	} else {
		sendErr = s.emailService.SendVerifyCode(email, code, purpose, locale, brand)
	}
	if sendErr != nil {
		// 未送达的验证码不能占用发送间隔，也不能顶替用户手里仍有效的上一封；删除失败只退回旧行为，不掩盖发信错误
		_ = s.codeRepo.Delete(record.ID)
		return sendErr
	}
	return nil
}

// shouldPreferBackupVerifyChannel 同一邮箱+用途累计达到第 N 次发送时切换另一通道。
// 仅统计当前有效期内的未核销验证码；验证成功或过期后自然从第 1 次重新开始。
func (s *Service) shouldPreferBackupVerifyChannel(email, purpose string, now time.Time) bool {
	if s.cfg == nil || s.codeRepo == nil {
		return false
	}
	retryCfg := s.cfg.Email.VerifyCodeRetry
	if !retryCfg.Enabled || retryCfg.SwitchOnAttempt < 2 {
		return false
	}
	count, err := s.codeRepo.CountActiveAttempts(email, strings.ToLower(purpose), now)
	if err != nil {
		logger.Warnw("verify_code_active_attempt_count_failed", "purpose", purpose, "error", err)
		return false
	}
	return count+1 >= int64(retryCfg.SwitchOnAttempt)
}

func normalizeEmail(email string) (string, error) {
	normalized := strings.ToLower(strings.TrimSpace(email))
	if normalized == "" {
		return "", ErrInvalidEmail
	}
	if _, err := mail.ParseAddress(normalized); err != nil {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}

// normalizeUserSuppliedEmail 用于注册 / 换绑等用户自填邮箱的入口，
// Telegram 占位邮箱仅由系统生成，不接受用户填写。
func normalizeUserSuppliedEmail(email string) (string, error) {
	normalized, err := normalizeEmail(email)
	if err != nil {
		return "", err
	}
	if telegramidentity.IsPlaceholderEmail(normalized) {
		return "", ErrInvalidEmail
	}
	return normalized, nil
}

// NormalizeEmail 统一邮箱格式
func NormalizeEmail(email string) (string, error) {
	return normalizeEmail(email)
}

// CheckUserSuppliedEmailAllowed 校验用户自填邮箱格式、占位邮箱与安全邮箱白名单。
func (s *Service) CheckUserSuppliedEmailAllowed(email string) (string, error) {
	normalized, err := normalizeUserSuppliedEmail(email)
	if err != nil {
		return "", err
	}
	if err := settingsapp.CheckEmailAllowedBySettings(normalized, s.settingService); err != nil {
		return "", err
	}
	return normalized, nil
}

func (s *Service) checkUserSuppliedEmailAllowed(email string) (string, error) {
	return s.CheckUserSuppliedEmailAllowed(email)
}

// isVerifyPurposeSupported 判断公开发信入口（SendVerifyCode）是否接受该用途。
// change_email_old / change_email_new 不在其中：它们只能由登录态的 SendChangeEmailCode
// 在校验用户身份、换绑模式和新邮箱占用后发送，公开入口接受会让未登录者向任意邮箱发信。
func isVerifyPurposeSupported(purpose string) bool {
	switch strings.ToLower(strings.TrimSpace(purpose)) {
	case constants.VerifyPurposeRegister, constants.VerifyPurposeReset, constants.VerifyPurposeTelegramBind:
		return true
	default:
		return false
	}
}

func resolveUserJWTExpireHours(cfg config.JWTConfig) int {
	if cfg.ExpireHours <= 0 {
		return 24
	}
	return cfg.ExpireHours
}

func resolveRememberMeExpireHours(cfg config.JWTConfig) int {
	if cfg.RememberMeExpireHours <= 0 {
		return resolveUserJWTExpireHours(cfg)
	}
	return cfg.RememberMeExpireHours
}

func resolveNicknameFromEmail(email string) string {
	parts := strings.SplitN(email, "@", 2)
	if len(parts) == 2 && strings.TrimSpace(parts[0]) != "" {
		return userdomain.SanitizeDisplayName(parts[0])
	}
	return userdomain.SanitizeDisplayName(email)
}

func resolveExpireMinutes(cfg config.VerifyCodeConfig) int {
	if cfg.ExpireMinutes <= 0 {
		return 10
	}
	return cfg.ExpireMinutes
}

func resolveSendIntervalSeconds(cfg config.VerifyCodeConfig) int {
	if cfg.SendIntervalSeconds <= 0 {
		return 60
	}
	return cfg.SendIntervalSeconds
}

func resolveMaxAttempts(cfg config.VerifyCodeConfig) int {
	if cfg.MaxAttempts <= 0 {
		return 5
	}
	return cfg.MaxAttempts
}

func resolveCodeLength(cfg config.VerifyCodeConfig) int {
	if cfg.Length < 4 || cfg.Length > 10 {
		return 6
	}
	return cfg.Length
}

func randomNumericCode(length int) (string, error) {
	var b strings.Builder
	for i := 0; i < length; i++ {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		b.WriteString(fmt.Sprintf("%d", n.Int64()))
	}
	return b.String(), nil
}
