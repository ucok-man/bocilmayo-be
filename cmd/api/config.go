package main

import (
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
	"github.com/ucok-man/bocilmayo-backend/internal/validator"
)

func init() {
	env := os.Getenv("BOCILMAYO_ENV")
	if env == "" {
		env = "development"
	}

	godotenv.Load(".env." + env)
	godotenv.Load()
}

type Config struct {
	Port     uint   `mapstructure:"PORT" validate:"required,port"`
	Env      string `mapstructure:"ENV" validate:"required,oneof=development staging production"`
	Database struct {
		Dsn         string        `mapstructure:"DB_DSN" validate:"required,url"`
		MaxOpenConn int           `mapstructure:"DB_MAX_OPEN_CONN" validate:"required,min=1,max=100"`
		MaxIdleConn int           `mapstructure:"DB_MAX_IDLE_CONN" validate:"required,min=1,max=100"`
		MaxIdleTime time.Duration `mapstructure:"DB_MAX_IDLE_TIME" validate:"required,min=1s"`
	} `mapstructure:",squash"`
	Duitku struct {
		MerchantCode     string `mapstructure:"DUITKU_MERCHANT_CODE" validate:"required"`
		APIKey           string `mapstructure:"DUITKU_API_KEY" validate:"required"`
		BaseURL          string `mapstructure:"DUITKU_BASE_URL" validate:"omitempty,url"`
		OrderCallbackURL string `mapstructure:"DUITKU_ORDER_CALLBACK_URL" validate:"required,url"`
		OrderReturnURL   string `mapstructure:"DUITKU_ORDER_RETURN_URL" validate:"required,url"`
		TopupCallbackURL string `mapstructure:"DUITKU_TOPUP_CALLBACK_URL" validate:"required,url"`
		TopupReturnURL   string `mapstructure:"DUITKU_TOPUP_RETURN_URL" validate:"required,url"`
		ExpiryPeriod     int    `mapstructure:"DUITKU_EXPIRY_PERIOD" validate:"required,min=1"`
	} `mapstructure:",squash"`
	Digiflazz struct {
		Username      string `mapstructure:"DIGIFLAZZ_USERNAME" validate:"required"`
		APIKey        string `mapstructure:"DIGIFLAZZ_API_KEY" validate:"required"`
		WebhookSecret string `mapstructure:"DIGIFLAZZ_WEBHOOK_SECRET" validate:"required"`
		CallbackURL   string `mapstructure:"DIGIFLAZZ_CALLBACK_URL" validate:"required,url"`
	} `mapstructure:",squash"`
	Fonnte struct {
		Tokens []string `mapstructure:"FONNTE_TOKENS" validate:"required,dive,required"`
	} `mapstructure:",squash"`

	Log struct {
		Level string `mapstructure:"LOG_LEVEL" validate:"required,oneof=debug info warn error"`
	} `mapstructure:",squash"`
	Cors struct {
		TrustedOrigins []string `mapstructure:"CORS_TRUSTED_ORIGINS" validate:"omitempty,dive,url"`
	} `mapstructure:",squash"`
	R2 struct {
		AccountID       string `mapstructure:"R2_ACCOUNT_ID" validate:"required"`
		AccessKeyID     string `mapstructure:"R2_ACCESS_KEY_ID" validate:"required"`
		SecretAccessKey string `mapstructure:"R2_SECRET_ACCESS_KEY" validate:"required"`
		BucketName      string `mapstructure:"R2_BUCKET_NAME" validate:"required"`
		PublicURL       string `mapstructure:"R2_PUBLIC_URL" validate:"required,url"`
	} `mapstructure:",squash"`
}

func NewConfig() (Config, error) {
	// Bind environment variables
	viper.SetEnvPrefix("BOCILMAYO")
	viper.AutomaticEnv()

	pflag.Uint("port", 3000, "API server port")
	pflag.String("env", "development", "Environment (development/staging/production)")
	pflag.String("db-dsn", "", "Database connection string")
	pflag.Int("db-max-open-conn", 25, "Database max open connections")
	pflag.Int("db-max-idle-conn", 25, "Database max idle connections")
	pflag.Duration("db-max-idle-time", 15*time.Minute, "Database max idle time")
	pflag.String("duitku-merchant-code", "", "Duitku merchant code")
	pflag.String("duitku-api-key", "", "Duitku API key")
	pflag.String("duitku-base-url", "", "Duitku base URL")
	pflag.String("duitku-order-callback-url", "", "Duitku order callback URL")
	pflag.String("duitku-order-return-url", "", "Duitku order return URL")
	pflag.String("duitku-topup-callback-url", "", "Duitku topup callback URL")
	pflag.String("duitku-topup-return-url", "", "Duitku topup return URL")
	pflag.Int("duitku-expiry-period", 10, "Duitku payment expiry period in minutes")
	pflag.String("digiflazz-username", "", "Digiflazz username")
	pflag.String("digiflazz-api-key", "", "Digiflazz API key")
	pflag.String("digiflazz-webhook-secret", "", "Digiflazz webhook secret")
	pflag.String("digiflazz-callback-url", "", "Digiflazz callback URL")
	pflag.String("log-level", "debug", "Log level (debug/info/warn/error)")
	pflag.StringSlice("cors-trusted-origins", []string{}, "Trusted CORS origins (comma separated)")
	pflag.StringSlice("fonnte-tokens", []string{}, "Fonnte API tokens (comma separated)")
	pflag.String("r2-account-id", "", "Cloudflare R2 account ID")
	pflag.String("r2-access-key-id", "", "Cloudflare R2 access key ID")
	pflag.String("r2-secret-access-key", "", "Cloudflare R2 secret access key")
	pflag.String("r2-bucket-name", "", "Cloudflare R2 bucket name")
	pflag.String("r2-public-url", "", "Cloudflare R2 public bucket URL")

	pflag.Usage = func() {
		w := pflag.CommandLine.Output()

		fmt.Fprintf(w, "Usage of %s:\n\n", os.Args[0])

		// Use PrintDefaults() to print the standard flag descriptions
		fmt.Fprintln(w, "Options:")
		pflag.PrintDefaults()

		// Print any custom postamble
		fmt.Fprintf(w, "\nEnvironment Variables:\n")
		fmt.Fprintln(w, "      BOCILMAYO_PORT")
		fmt.Fprintln(w, "      BOCILMAYO_ENV")
		fmt.Fprintln(w, "      BOCILMAYO_DB_DSN")
		fmt.Fprintln(w, "      BOCILMAYO_DB_MAX_OPEN_CONN")
		fmt.Fprintln(w, "      BOCILMAYO_DB_MAX_IDLE_CONN")
		fmt.Fprintln(w, "      BOCILMAYO_DB_MAX_IDLE_TIME")
		fmt.Fprintln(w, "      BOCILMAYO_DUITKU_MERCHANT_CODE")
		fmt.Fprintln(w, "      BOCILMAYO_DUITKU_API_KEY")
		fmt.Fprintln(w, "      BOCILMAYO_DUITKU_BASE_URL (optional; defaults to sandbox in non-production and passport in production)")
		fmt.Fprintln(w, "      BOCILMAYO_DUITKU_ORDER_CALLBACK_URL")
		fmt.Fprintln(w, "      BOCILMAYO_DUITKU_ORDER_RETURN_URL")
		fmt.Fprintln(w, "      BOCILMAYO_DUITKU_TOPUP_CALLBACK_URL")
		fmt.Fprintln(w, "      BOCILMAYO_DUITKU_TOPUP_RETURN_URL")
		fmt.Fprintln(w, "      BOCILMAYO_DUITKU_EXPIRY_PERIOD (optional; defaults to 10 minutes)")
		fmt.Fprintln(w, "      BOCILMAYO_DIGIFLAZZ_USERNAME")
		fmt.Fprintln(w, "      BOCILMAYO_DIGIFLAZZ_API_KEY")
		fmt.Fprintln(w, "      BOCILMAYO_DIGIFLAZZ_WEBHOOK_SECRET")
		fmt.Fprintln(w, "      BOCILMAYO_DIGIFLAZZ_CALLBACK_URL")
		fmt.Fprintln(w, "      BOCILMAYO_LOG_LEVEL")
		fmt.Fprintln(w, "      BOCILMAYO_CORS_TRUSTED_ORIGINS")
		fmt.Fprintln(w, "      BOCILMAYO_FONNTE_TOKENS")
		fmt.Fprintln(w, "      BOCILMAYO_R2_ACCOUNT_ID")
		fmt.Fprintln(w, "      BOCILMAYO_R2_ACCESS_KEY_ID")
		fmt.Fprintln(w, "      BOCILMAYO_R2_SECRET_ACCESS_KEY")
		fmt.Fprintln(w, "      BOCILMAYO_R2_BUCKET_NAME")
		fmt.Fprintln(w, "      BOCILMAYO_R2_PUBLIC_URL")
	}

	pflag.Parse()

	// Bind flags to Viper keys, flags override environment
	flagBindings := map[string]string{
		"PORT":                     "port",
		"ENV":                      "env",
		"DB_DSN":                   "db-dsn",
		"DB_MAX_OPEN_CONN":         "db-max-open-conn",
		"DB_MAX_IDLE_CONN":         "db-max-idle-conn",
		"DB_MAX_IDLE_TIME":         "db-max-idle-time",
		"DUITKU_MERCHANT_CODE":     "duitku-merchant-code",
		"DUITKU_API_KEY":           "duitku-api-key",
		"DUITKU_BASE_URL":          "duitku-base-url",
		"DUITKU_ORDER_CALLBACK_URL": "duitku-order-callback-url",
		"DUITKU_ORDER_RETURN_URL":   "duitku-order-return-url",
		"DUITKU_TOPUP_CALLBACK_URL": "duitku-topup-callback-url",
		"DUITKU_TOPUP_RETURN_URL":   "duitku-topup-return-url",
		"DUITKU_EXPIRY_PERIOD":     "duitku-expiry-period",
		"DIGIFLAZZ_USERNAME":       "digiflazz-username",
		"DIGIFLAZZ_API_KEY":        "digiflazz-api-key",
		"DIGIFLAZZ_WEBHOOK_SECRET": "digiflazz-webhook-secret",
		"DIGIFLAZZ_CALLBACK_URL":   "digiflazz-callback-url",
		"LOG_LEVEL":                "log-level",
		"CORS_TRUSTED_ORIGINS":     "cors-trusted-origins",
		"FONNTE_TOKENS":            "fonnte-tokens",
		"R2_ACCOUNT_ID":            "r2-account-id",
		"R2_ACCESS_KEY_ID":         "r2-access-key-id",
		"R2_SECRET_ACCESS_KEY":     "r2-secret-access-key",
		"R2_BUCKET_NAME":           "r2-bucket-name",
		"R2_PUBLIC_URL":            "r2-public-url",
	}
	for viperKey, flagName := range flagBindings {
		if err := viper.BindPFlag(viperKey, pflag.Lookup(flagName)); err != nil {
			return Config{}, fmt.Errorf("failed to bind flag %q: %w", flagName, err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return Config{}, fmt.Errorf("unable to decode config: %w", err)
	}

	validate := validator.New()
	if err := validate.Struct(&cfg); err != nil {
		return Config{}, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}
