package authorization

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"

	"myapp/internal/cache"
	"myapp/internal/sms"
	"myapp/util/otp"
)

var (
	ErrEmailInUse            = errors.New("email is already in use")
	ErrPhoneInUse            = errors.New("phone number is already in use")
	ErrPendingEmailInUse     = errors.New("email has a pending registration")
	ErrPendingPhoneInUse     = errors.New("phone number has a pending registration")
	ErrUserAlreadyExists     = errors.New("user with this email already exists") // Deprecated: use ErrEmailInUse
	ErrInvalidPassword       = errors.New("invalid password")
	ErrUserNotFound          = errors.New("user not found")
	ErrPendingUserNotFound   = errors.New("pending registration not found")
	ErrOTPNotFound           = errors.New("no active OTP found")
	ErrOTPInvalid            = errors.New("invalid OTP")
	ErrOTPExpired            = errors.New("OTP has expired")
	ErrResendTooSoon         = errors.New("please wait before requesting a new OTP")
)

type AuthService interface {
	Register(form *RegisterForm) (*User, error)
	VerifyOTP(form *VerifyOTPForm) error
	ResendOTP(form *ResendOTPForm) error
}

type authService struct {
	repository  UserRepository
	smsService  sms.Service
	cacheClient *cache.Client
}

func NewAuthService(repository UserRepository, smsService sms.Service, cacheClient *cache.Client) AuthService {
	return &authService{
		repository:  repository,
		smsService:  smsService,
		cacheClient: cacheClient,
	}
}

func (s *authService) Register(form *RegisterForm) (*User, error) {
	ctx := context.Background()

	// 1. Check for verified users in PostgreSQL first
	if _, err := s.repository.GetByEmail(form.Email); err != pgx.ErrNoRows {
		if err != nil {
			return nil, err
		}
		return nil, ErrEmailInUse
	}

	if _, err := s.repository.GetByPhoneNumber(form.PhoneNumber); err != pgx.ErrNoRows {
		if err != nil {
			return nil, err
		}
		return nil, ErrPhoneInUse
	}

	// 2. Check for pending registrations in cache
	conflictField, err := s.cacheClient.CheckPendingUserExists(ctx, form.Email, form.PhoneNumber)
	if err != nil {
		return nil, fmt.Errorf("failed to check pending users: %w", err)
	}
	if conflictField == "email" {
		return nil, ErrPendingEmailInUse
	}
	if conflictField == "phone" {
		return nil, ErrPendingPhoneInUse
	}

	// 3. Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(form.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// 4. Generate OTP
	otpCode, err := otp.Generate(6)
	if err != nil {
		return nil, fmt.Errorf("failed to generate OTP: %w", err)
	}

	otpHash, err := otp.Hash(otpCode)
	if err != nil {
		return nil, fmt.Errorf("failed to hash OTP: %w", err)
	}

	// 5. Create pending user object
	userID := uuid.New()
	pendingUser := &cache.PendingUser{
		UserID:       userID.String(),
		Email:        form.Email,
		PhoneNumber:  form.PhoneNumber,
		PasswordHash: string(hashedPassword),
		FirstName:    form.FirstName,
		OTPHash:      otpHash,
		CreatedAt:    time.Now(),
	}

	if form.LastName != "" {
		pendingUser.LastName = &form.LastName
	}

	// 6. Store pending user in cache with atomic pointer creation
	if err := s.cacheClient.SetPendingUserWithPointers(ctx, pendingUser); err != nil {
		return nil, fmt.Errorf("failed to store pending user: %w", err)
	}

	// 7. Send OTP via SMS
	message := fmt.Sprintf("Your verification code is: %s. Valid for 15 minutes.", otpCode)
	if err := s.smsService.Send(form.PhoneNumber, message); err != nil {
		// If SMS fails, we should clean up the cache entry
		_ = s.cacheClient.DeletePendingUserWithPointers(ctx, pendingUser)
		return nil, fmt.Errorf("failed to send OTP: %w", err)
	}

	// 8. Return a temporary user object for the response
	user := &User{
		ID:          userID,
		Email:       form.Email,
		FirstName:   form.FirstName,
		PhoneNumber: form.PhoneNumber,
		IsVerified:  false,
		CreatedAt:   pendingUser.CreatedAt,
		UpdatedAt:   pendingUser.CreatedAt,
	}

	if form.LastName != "" {
		user.LastName = &form.LastName
	}

	return user, nil
}


func (s *authService) VerifyOTP(form *VerifyOTPForm) error {
	ctx := context.Background()

	// 1. Get pending user from cache
	pendingUser, err := s.cacheClient.GetPendingUserByID(ctx, form.UserID)
	if err != nil {
		return fmt.Errorf("failed to get pending user: %w", err)
	}
	if pendingUser == nil {
		return ErrPendingUserNotFound
	}

	// 2. Verify OTP
	if !otp.Verify(form.OTP, pendingUser.OTPHash) {
		return ErrOTPInvalid
	}

	// 3. Create verified user in PostgreSQL
	user := &User{
		ID:           uuid.MustParse(pendingUser.UserID),
		Email:        pendingUser.Email,
		PasswordHash: pendingUser.PasswordHash,
		FirstName:    pendingUser.FirstName,
		LastName:     pendingUser.LastName,
		PhoneNumber:  pendingUser.PhoneNumber,
		IsVerified:   true, // Mark as verified
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	createdUser, err := s.repository.Create(user)
	if err != nil {
		// Per business rule: if DB write fails, leave cache intact for retry
		return fmt.Errorf("failed to create verified user: %w", err)
	}

	// 4. Only after successful DB write, delete from cache
	if err := s.cacheClient.DeletePendingUserWithPointers(ctx, pendingUser); err != nil {
		// Log this error but don't fail the operation since user is already created
		// This is a cleanup operation and doesn't affect the user's verification status
		fmt.Printf("Warning: failed to clean up pending user from cache: %v\n", err)
	}

	_ = createdUser // Satisfy linter - user creation was successful
	return nil
}

func (s *authService) ResendOTP(form *ResendOTPForm) error {
	ctx := context.Background()

	// 1. Get pending user from cache
	pendingUser, err := s.cacheClient.GetPendingUserByID(ctx, form.UserID)
	if err != nil {
		return fmt.Errorf("failed to get pending user: %w", err)
	}
	if pendingUser == nil {
		return ErrPendingUserNotFound
	}

	// 2. Check rate limiting (1 minute cooldown)
	timeSinceCreated := time.Since(pendingUser.CreatedAt)
	if timeSinceCreated < time.Minute {
		return ErrResendTooSoon
	}

	// 3. Generate new OTP
	otpCode, err := otp.Generate(6)
	if err != nil {
		return fmt.Errorf("failed to generate OTP: %w", err)
	}

	otpHash, err := otp.Hash(otpCode)
	if err != nil {
		return fmt.Errorf("failed to hash OTP: %w", err)
	}

	// 4. Update pending user with new OTP and timestamp
	pendingUser.OTPHash = otpHash
	pendingUser.CreatedAt = time.Now() // Update timestamp for rate limiting

	// 5. Update cache with new OTP data
	if err := s.cacheClient.SetPendingUserWithPointers(ctx, pendingUser); err != nil {
		return fmt.Errorf("failed to update pending user: %w", err)
	}

	// 6. Send new OTP via SMS
	message := fmt.Sprintf("Your verification code is: %s. Valid for 15 minutes.", otpCode)
	if err := s.smsService.Send(pendingUser.PhoneNumber, message); err != nil {
		return fmt.Errorf("failed to send OTP: %w", err)
	}

	return nil
}