package authorization

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/jackc/pgx/v5"
	"github.com/rs/zerolog"

	e "myapp/api/resource/common/err"
	l "myapp/api/resource/common/log"
	"myapp/internal/cache"
	"myapp/internal/sms"
	ctxUtil "myapp/util/ctx"
	"myapp/util/dberr"
	validatorUtil "myapp/util/validator"
)

type API struct {
	logger      *zerolog.Logger
	validator   *validator.Validate
	authService AuthService
}

func New(logger *zerolog.Logger, validator *validator.Validate, db *pgx.Conn, cacheClient *cache.Client) *API {
	userRepo := NewUserRepository(db)
	smsService := sms.NewLoggingService(logger)
	otpRepo := NewOTPRepository(cacheClient.RedisClient())
	authService := NewAuthService(userRepo, smsService, cacheClient, otpRepo)

	return &API{
		logger:      logger,
		validator:   validator,
		authService: authService,
	}
}

// Register godoc
//
//	@summary		Register user
//	@description	Register user
//	@tags			auth
//	@accept			json
//	@produce		json
//	@param			body	body		RegisterForm	true	"Registration form"
//	@success		202		{object}	RegisterResponseDTO
//	@failure		400		{object}	err.Error
//	@failure		409		{object}	err.Error
//	@failure		422		{object}	err.Errors
//	@failure		500		{object}	err.Error
//	@router			/auth/register [post]
func (a *API) Register(w http.ResponseWriter, r *http.Request) {
	reqID := ctxUtil.RequestID(r.Context())

	form := &RegisterForm{}
	if err := json.NewDecoder(r.Body).Decode(form); err != nil {
		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
		e.BadRequest(w, e.RespJSONDecodeFailure)
		return
	}

	if err := a.validator.Struct(form); err != nil {
		respBody, err := json.Marshal(validatorUtil.ToErrResponse(err))
		if err != nil {
			a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
			e.ServerError(w, e.RespJSONEncodeFailure)
			return
		}

		e.ValidationErrors(w, respBody)
		return
	}

	user, err := a.authService.Register(form)
	if err != nil {
		// Check for proactive business errors from the service
		if errors.Is(err, ErrEmailInUse) {
			a.logger.Info().Str(l.KeyReqID, reqID).Str("email", form.Email).Msg("registration attempt with existing email")
			e.Conflict(w, "User with this email already exists")
			return
		}
		if errors.Is(err, ErrPhoneInUse) {
			a.logger.Info().Str(l.KeyReqID, reqID).Str("phone", form.PhoneNumber).Msg("registration attempt with existing phone number")
			e.Conflict(w, "User with this phone number already exists")
			return
		}
		if errors.Is(err, ErrPendingEmailInUse) {
			a.logger.Info().Str(l.KeyReqID, reqID).Str("email", form.Email).Msg("registration attempt with pending email")
			e.Conflict(w, "Email has a pending registration. Please verify or wait for it to expire.")
			return
		}
		if errors.Is(err, ErrPendingPhoneInUse) {
			a.logger.Info().Str(l.KeyReqID, reqID).Str("phone", form.PhoneNumber).Msg("registration attempt with pending phone number")
			e.Conflict(w, "Phone number has a pending registration. Please verify or wait for it to expire.")
			return
		}
		// Backward compatibility
		if errors.Is(err, ErrUserAlreadyExists) {
			a.logger.Info().Str(l.KeyReqID, reqID).Str("email", form.Email).Msg("registration attempt with existing email")
			e.Conflict(w, "User with this email already exists")
			return
		}

		// Check for reactive, structured DB errors from the repository
		var dbErr *dberr.DBError
		if errors.As(err, &dbErr) {
			if dbErr.Code == "23505" { // Unique Violation
				switch dbErr.ConstraintName {
				case "users_email_key":
					a.logger.Info().Str(l.KeyReqID, reqID).Str("email", form.Email).Msg("database constraint violation: email already exists")
					e.Conflict(w, "User with this email already exists")
				case "users_phone_number_key":
					a.logger.Info().Str(l.KeyReqID, reqID).Str("phone", form.PhoneNumber).Msg("database constraint violation: phone number already exists")
					e.Conflict(w, "User with this phone number already exists")
				default:
					// A generic conflict for any other unique constraint
					a.logger.Info().Str(l.KeyReqID, reqID).Str("constraint", dbErr.ConstraintName).Msg("database constraint violation: unique constraint failed")
					e.Conflict(w, "A user with these details already exists")
				}
				return
			}
		}

		// Fallback for all other unexpected errors
		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("unhandled registration error")
		e.ServerError(w, e.RespDBDataInsertFailure)
		return
	}

	w.WriteHeader(http.StatusAccepted)

	response := &RegisterResponseDTO{
		ID:      user.ID.String(),
		Message: "Registration successful. Please verify your phone number using the OTP sent to " + user.PhoneNumber,
	}

	if err := json.NewEncoder(w).Encode(response); err != nil {
		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
		return
	}

	a.logger.Info().Str(l.KeyReqID, reqID).Str("id", user.ID.String()).Str("email", user.Email).Str("phone", user.PhoneNumber).Msg("new user registered, OTP sent")
}

// VerifyOTP godoc
//
//	@summary		Verify OTP
//	@description	Verify OTP to activate user account
//	@tags			auth
//	@accept			json
//	@produce		json
//	@param			body	body	VerifyOTPForm	true	"OTP verification form"
//	@success		200		{object}	map[string]string
//	@failure		400		{object}	err.Error
//	@failure		422		{object}	err.Errors
//	@failure		500		{object}	err.Error
//	@router			/auth/verify-otp [post]
func (a *API) VerifyOTP(w http.ResponseWriter, r *http.Request) {
	reqID := ctxUtil.RequestID(r.Context())

	form := &VerifyOTPForm{}
	if err := json.NewDecoder(r.Body).Decode(form); err != nil {
		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
		e.BadRequest(w, e.RespJSONDecodeFailure)
		return
	}

	if err := a.validator.Struct(form); err != nil {
		respBody, err := json.Marshal(validatorUtil.ToErrResponse(err))
		if err != nil {
			a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
			e.ServerError(w, e.RespJSONEncodeFailure)
			return
		}

		e.ValidationErrors(w, respBody)
		return
	}

	err := a.authService.VerifyOTP(form)
	if err != nil {
		if errors.Is(err, ErrPendingUserNotFound) {
			e.BadRequest(w, []byte(`{"error": "pending registration not found or expired"}`))
			return
		}
		if errors.Is(err, ErrOTPInvalid) {
			e.BadRequest(w, []byte(`{"error": "invalid OTP"}`))
			return
		}
		// Keep backward compatibility for now
		if errors.Is(err, ErrUserNotFound) {
			e.BadRequest(w, []byte(`{"error": "user not found"}`))
			return
		}
		if errors.Is(err, ErrOTPNotFound) {
			e.BadRequest(w, []byte(`{"error": "no active OTP found"}`))
			return
		}
		if errors.Is(err, ErrOTPExpired) {
			e.BadRequest(w, []byte(`{"error": "OTP has expired"}`))
			return
		}

		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
		e.ServerError(w, e.RespDBDataAccessFailure)
		return
	}

	response := map[string]string{"message": "Account verified successfully"}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
		return
	}

	a.logger.Info().Str(l.KeyReqID, reqID).Str("userId", form.UserID).Msg("user verification successful")
}

// ResendOTP godoc
//
//	@summary		Resend OTP
//	@description	Resend OTP for user verification
//	@tags			auth
//	@accept			json
//	@produce		json
//	@param			body	body	ResendOTPForm	true	"Resend OTP form"
//	@success		202		{object}	map[string]string
//	@failure		400		{object}	err.Error
//	@failure		422		{object}	err.Errors
//	@failure		429		{object}	err.Error
//	@failure		500		{object}	err.Error
//	@router			/auth/resend-otp [post]
func (a *API) ResendOTP(w http.ResponseWriter, r *http.Request) {
	reqID := ctxUtil.RequestID(r.Context())

	form := &ResendOTPForm{}
	if err := json.NewDecoder(r.Body).Decode(form); err != nil {
		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
		e.BadRequest(w, e.RespJSONDecodeFailure)
		return
	}

	if err := a.validator.Struct(form); err != nil {
		respBody, err := json.Marshal(validatorUtil.ToErrResponse(err))
		if err != nil {
			a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
			e.ServerError(w, e.RespJSONEncodeFailure)
			return
		}

		e.ValidationErrors(w, respBody)
		return
	}

	err := a.authService.ResendOTP(form)
	if err != nil {
		if errors.Is(err, ErrPendingUserNotFound) {
			e.BadRequest(w, []byte(`{"error": "pending registration not found or expired"}`))
			return
		}
		if errors.Is(err, ErrResendTooSoon) {
			w.WriteHeader(http.StatusTooManyRequests)
			w.Header().Set("Content-Type", "application/json")
			w.Write([]byte(`{"error": "please wait before requesting a new OTP"}`))
			return
		}
		// Keep backward compatibility for now
		if errors.Is(err, ErrUserNotFound) {
			e.BadRequest(w, []byte(`{"error": "user not found"}`))
			return
		}

		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
		e.ServerError(w, e.RespDBDataAccessFailure)
		return
	}

	w.WriteHeader(http.StatusAccepted)
	response := map[string]string{"message": "New OTP sent successfully"}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		a.logger.Error().Str(l.KeyReqID, reqID).Err(err).Msg("")
		return
	}

	a.logger.Info().Str(l.KeyReqID, reqID).Str("userId", form.UserID).Msg("OTP resent successfully")
}
