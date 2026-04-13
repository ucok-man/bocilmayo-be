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
		"PORT":                 "port",
		"ENV":                  "env",
		"DB_DSN":               "db-dsn",
		"DB_MAX_OPEN_CONN":     "db-max-open-conn",
		"DB_MAX_IDLE_CONN":     "db-max-idle-conn",
		"DB_MAX_IDLE_TIME":     "db-max-idle-time",
		"LOG_LEVEL":            "log-level",
		"CORS_TRUSTED_ORIGINS": "cors-trusted-origins",
		"FONNTE_TOKENS":        "fonnte-tokens",
		"R2_ACCOUNT_ID":        "r2-account-id",
		"R2_ACCESS_KEY_ID":     "r2-access-key-id",
		"R2_SECRET_ACCESS_KEY": "r2-secret-access-key",
		"R2_BUCKET_NAME":       "r2-bucket-name",
		"R2_PUBLIC_URL":        "r2-public-url",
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
