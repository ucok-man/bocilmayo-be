package main

import (
	"errors"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/ucok-man/bocilmayo-backend/cmd/api/dto"
	"github.com/ucok-man/bocilmayo-backend/internal/data"
)

// frontSignUpHandler godoc
// @Summary     Sign up
// @Description Register a new user account. Sends OTP to WhatsApp for verification.
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body body dto.FrontSignUpDTO true "Sign up payload"
// @Success     201 {object} swaggerUserResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /signup [post]
func (app *application) frontSignUpHandler(ctx *echo.Context) error {
	var dto dto.FrontSignUpDTO
	if err := ctx.Bind(&dto); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&dto); err != nil {
		return app.ErrFailedValidation(err)
	}

	valid, err := app.fonnte.ValidatePhoneNumber(dto.PhoneNumber, dto.CountryCode)
	if err != nil {
		return app.ErrInternalServer(err, "[frontSignUpHandler] failed to validate phone number with fonnte", ctx.Request())
	}

	if !valid {
		return app.ErrFailedValidation(envelope{"phone_number": "phone number is not valid wa number"})
	}

	user := data.User{
		Username:    dto.Username,
		PhoneNumber: dto.PhoneNumber,
		CountryCode: dto.CountryCode,
		Image:       "",
		Verified:    false,
	}

	if err := user.Password.Set(dto.Password); err != nil {
		return app.ErrInternalServer(err, "[frontSignUpHandler] failed to set password", ctx.Request())
	}

	if err := app.models.Users.InsertOne(&user); err != nil {
		switch {
		case errors.Is(err, data.ErrDuplicateUsername):
			return app.ErrDuplicateUsername()
		case errors.Is(err, data.ErrDuplicatePhoneNumber):
			return app.ErrDuplicatePhoneNumber()
		default:
			return app.ErrInternalServer(err, "[frontSignUpHandler] failed to insert user", ctx.Request())
		}
	}

	userRole, err := app.models.Roles.GetOneByName(data.RoleUser)
	if err != nil {
		return app.ErrInternalServer(err, "[frontSignUpHandler] failed to get user role", ctx.Request())
	}

	if err := app.models.Roles.AssignOneForUser(user.ID, userRole.ID); err != nil {
		return app.ErrInternalServer(err, "[frontSignUpHandler] failed to assign role for user", ctx.Request())
	}

	otpToken, err := app.models.Tokens.NewOTPToken(user.ID, 15*time.Minute, data.ScopeOTPActivation)
	if err != nil {
		return app.ErrInternalServer(err, "[frontSignUpHandler] failed to create OTP token", ctx.Request())
	}

	app.background(func() {
		message, err := app.renderMessageTemplate("user-otp-signup.tmpl", envelope{
			"Username":     user.Username,
			"OTP":          otpToken.ValuePlain,
			"OTPExpiresAt": otpToken.Expiry,
		})
		if err != nil {
			app.logger.Error("failed to render signup OTP template", "error", err, "user_id", user.ID)
			return
		}

		res, err := app.fonnte.SendTextMessage(user.PhoneNumber, message, user.CountryCode)
		if err != nil {
			app.logger.Error("failed to send signup OTP message", "error", err, "response", res, "user_id", user.ID)
		}
	})

	return ctx.JSON(http.StatusCreated, envelope{"user": user})
}

// activateAccountHandler godoc
// @Summary     Activate Account
// @Description Activate user account by verifying OTP code sent to user's WhatsApp number
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body body dto.FrontActivateAccountDTO true "Activate Account payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /activate-account [post]
func (app *application) frontVerifyAccountHandler(ctx *echo.Context) error {
	var dto dto.FrontVerifyAccountDTO
	if err := ctx.Bind(&dto); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&dto); err != nil {
		return app.ErrFailedValidation(err)
	}

	_, err := app.models.Tokens.GetOneForUser(data.ScopeOTPActivation, dto.UserID, dto.OTPCode)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrInvalidOTPCode()
		default:
			return app.ErrInternalServer(err, "[frontVerifyAccountHandler] failed to get OTP token for user", ctx.Request())
		}
	}

	user, err := app.models.Users.GetOneByID(dto.UserID)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[frontVerifyAccountHandler] failed to get user by id", ctx.Request())
		}
	}

	user.Verified = true
	err = app.models.Users.UpdateOne(user)
	if err != nil {
		return app.ErrInternalServer(err, "[frontActivateAccountHandler] failed to update user verification status", ctx.Request())
	}

	err = app.models.Tokens.DeleteManyForUser(data.ScopeOTPActivation, dto.UserID)
	if err != nil {
		return app.ErrInternalServer(err, "[frontActivateAccountHandler] failed to delete OTP tokens for user", ctx.Request())
	}

	authToken, err := app.models.Tokens.NewRandomToken(user.ID, 24*time.Hour, data.ScopeAuthentication)
	if err != nil {
		return app.ErrInternalServer(err, "[frontActivateAccountHandler] failed to create authentication token", ctx.Request())
	}

	// set cookie
	ctx.SetCookie(&http.Cookie{
		Name:     SESSION_COOKIE_NAME,
		Value:    authToken.ValuePlain,
		Expires:  authToken.Expiry,
		HttpOnly: true,
		Secure:   app.config.Env == "production",
		SameSite: http.SameSiteLaxMode,
		Path:     "/",
	})

	message, err := app.renderMessageTemplate("user-welcome.tmpl", envelope{
		"Username": user.Username,
	})
	if err != nil {
		return app.ErrInternalServer(err, "[frontActivateAccountHandler] failed to render welcome template", ctx.Request())
	}

	app.background(func() {
		res, sendErr := app.fonnte.SendTextMessage(user.PhoneNumber, message, user.CountryCode)
		if sendErr != nil {
			app.logger.Error("failed to send welcome message", "error", sendErr, "response", res, "user_id", user.ID)
		}
	})

	return ctx.JSON(http.StatusOK, envelope{"user": user, "message": "Account verified successfully"})
}

// frontSignInHandler godoc
// @Summary     Sign in (front)
// @Description Authenticate as a front-end user
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body body dto.SignInDTO true "Sign in payload"
// @Success     200 {object} swaggerSignInResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /signin [post]
func (app *application) frontSignInHandler(ctx *echo.Context) error {
	return app.signinHelper(ctx, data.PermFrontSignIn)
}

// frontRequestOTPHandler godoc
// @Summary     Request OTP
// @Description Request OTP for account activation by phone number
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body body dto.FrontRequestOTPDTO true "Request OTP payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 404 {object} swagger404ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /request-otp [post]
func (app *application) frontRequestOTPHandler(ctx *echo.Context) error {
	var dto dto.FrontRequestOTPDTO
	if err := ctx.Bind(&dto); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&dto); err != nil {
		return app.ErrFailedValidation(err)
	}

	user, err := app.models.Users.GetOneByUsername(dto.Username)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrNotFoundRecord()
		default:
			return app.ErrInternalServer(err, "[frontRequestOTPHandler] failed to get user by username", ctx.Request())
		}
	}

	if user.IsVerified() {
		return app.ErrFailedValidation(envelope{"username": "user with this username is already verified"})
	}

	user.Roles, err = app.models.Roles.GetManyForUser(user.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[frontRequestOTPHandler] failed to get roles for user", ctx.Request())
	}

	hasPermission, err := app.models.Permissions.HasPermission(data.PermFrontRequestOTP, user.Roles)
	if err != nil {
		return app.ErrInternalServer(err, "[frontRequestOTPHandler] failed to check permissions", ctx.Request())
	}

	if !hasPermission {
		return app.ErrNotFoundRecord()
	}

	otpToken, err := app.models.Tokens.NewOTPToken(user.ID, 15*time.Minute, data.Scope(dto.Scope))
	if err != nil {
		return app.ErrInternalServer(err, "[frontRequestOTPHandler] failed to create OTP token", ctx.Request())
	}

	app.background(func() {
		res, err := app.fonnte.SendOTPMessage(user.PhoneNumber, user.CountryCode, otpToken.ValuePlain, data.Scope(dto.Scope))
		if err != nil {
			app.logger.Error("failed to send OTP message", "error", err, "response", res, "user_id", user.ID)
		}
	})

	return ctx.JSON(http.StatusOK, envelope{"message": "OTP sent successfully"})
}

// frontResetPasswordHandler godoc
// @Summary     Reset Password
// @Description Reset account password using OTP code
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body body dto.FrontResetPasswordDTO true "Reset password payload"
// @Success     200 {object} swaggerMessageResponse
// @Failure 400 {object} swagger400ErrorEnvelope
// @Failure 401 {object} swagger401ErrorEnvelope
// @Failure 422 {object} swagger422ErrorEnvelope
// @Failure 500 {object} swagger500ErrorEnvelope
// @Router      /reset-password [post]
func (app *application) frontResetPasswordHandler(ctx *echo.Context) error {
	var dto dto.FrontResetPasswordDTO
	if err := ctx.Bind(&dto); err != nil {
		return app.ErrBadRequest(err.Error())
	}

	if err := ctx.Validate(&dto); err != nil {
		return app.ErrFailedValidation(err)
	}

	user, err := app.models.Users.GetOneForToken(data.ScopePasswordReset, dto.OTPCode)
	if err != nil {
		switch {
		case errors.Is(err, data.ErrRecordNotFound):
			return app.ErrInvalidOTPCode()
		default:
			return app.ErrInternalServer(err, "[frontResetPasswordHandler] failed to get user for password reset token", ctx.Request())
		}
	}

	err = user.Password.Set(dto.NewPassword)
	if err != nil {
		return app.ErrInternalServer(err, "[frontResetPasswordHandler] failed to set new password", ctx.Request())
	}

	err = app.models.Users.UpdateOne(user)
	if err != nil {
		return app.ErrInternalServer(err, "[frontResetPasswordHandler] failed to update user password", ctx.Request())
	}

	err = app.models.Tokens.DeleteManyForUser(data.ScopePasswordReset, user.ID)
	if err != nil {
		return app.ErrInternalServer(err, "[frontResetPasswordHandler] failed to delete password reset tokens for user", ctx.Request())
	}

	return ctx.JSON(http.StatusOK, envelope{"message": "Password updated successfully"})
}
