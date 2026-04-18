package dto

type FrontSignUpDTO struct {
	Username    string `json:"username" validate:"required,min=3,max=255"`
	Email       string `json:"email" validate:"required,email"`
	Password    string `json:"password" validate:"required,min=8,max=72,containsany=!@#$%^&*()_+-=[]{}.<>?/,containsany=0123456789,containsany=ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
	PhoneNumber string `json:"phone_number" validate:"required,number,min=5,max=15"`
	CountryCode string `json:"country_code" validate:"required,number,min=1,max=3"`
}

type SignInDTO struct {
	Username string `json:"username" validate:"required,min=3,max=255"`
	// Password string `json:"password" validate:"required,min=8,max=72,containsany=!@#$%^&*()_+-=[]{}.<>?/,containsany=0123456789,containsany=ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
	Password string `json:"password" validate:"required,min=8,max=72"`
}

type FrontActivateAccountDTO struct {
	UserID  int64  `json:"user_id" validate:"required"`
	OTPCode string `json:"otp_code" validate:"required,len=6,number"`
}

type FrontRequestOTPDTO struct {
	PhoneNumber string `json:"phone_number" validate:"required,number,min=5,max=15"`
	CountryCode string `json:"country_code" validate:"required,number,min=1,max=3"`
	Scope       string `json:"scope" validate:"required,oneof=otp_activation otp_password_reset"`
}

type FrontResetPasswordDTO struct {
	OTPCode     string `json:"otp_code" validate:"required,len=6,number"`
	NewPassword string `json:"new_password" validate:"required,min=8,max=72,containsany=!@#$%^&*()_+-=[]{}.<>?/,containsany=0123456789,containsany=ABCDEFGHIJKLMNOPQRSTUVWXYZ"`
}
