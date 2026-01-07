package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

// Config holds OTP service configuration including DB connection and HTTP settings.
type Config struct {
	Env           string      `mapstructure:"env"`
	DB            DBConfig    `mapstructure:"db"`
	MigrationsDir string      `mapstructure:"-"`
	RoutePrefix   string      `mapstructure:"-"`
}

// DBConfig holds database configuration.
type DBConfig struct {
	URL    string `mapstructure:"url"`
	Driver string `mapstructure:"-"`
}

var Cfg *Config

// bindEnvVariables binds environment variables to Viper keys.
func bindEnvVariables() {
	viper.BindEnv("env", "APP_ENV")
	viper.BindEnv("db.url", "OTP_DB_DSN")
	viper.BindEnv("db.driver", "OTP_DB_DRIVER")
}

// LoadConfig loads OTP service configuration using Viper.
// It loads from .env file, then reads config.yaml, merges config-{env}.yaml, and binds environment variables.
func LoadConfig() (*Config, error) {
	// Load ENV from .env file
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("error loading .env file: %w", err)
	}

	defaultConfigName := "config"
	configPath := "internal/services/otp/config"

	// Setting up default configs
	viper.SetConfigName(defaultConfigName)
	viper.AddConfigPath(configPath)
	viper.SetConfigType("yaml")

	// Read default configs
	if err := viper.ReadInConfig(); err != nil {
		return nil, fmt.Errorf("error reading viper config: %w", err)
	}

	// Resolving env and setting env specific config
	env := strings.ToLower(os.Getenv("APP_ENV"))
	if env == "" {
		env = "dev"
	}

	logrus.Infof("reading profile: %s", env)

	// Merging env configs (e.g., config-dev.yaml)
	if env != "" {
		envConfigName := defaultConfigName + "-" + env
		viper.SetConfigName(envConfigName)
		if err := viper.MergeInConfig(); err != nil {
			return nil, fmt.Errorf("error merging env specific config: %w", err)
		}
	}

	// Bind environment variables (these override YAML values)
	bindEnvVariables()

	Cfg = &Config{}

	// Unmarshal config to struct
	if err := viper.Unmarshal(Cfg); err != nil {
		return nil, fmt.Errorf("error in converting config to struct: %w", err)
	}

	// Set defaults and validate
	setDefaults(Cfg)
	if err := validate(Cfg); err != nil {
		return nil, err
	}

	return Cfg, nil
}

// setDefaults applies default values to config fields that are not set.
func setDefaults(cfg *Config) {
	type defaultField struct {
		ptr   *string
		value string
	}

	defaults := map[string]defaultField{
		"migrationsDir": {&cfg.MigrationsDir, "internal/services/otp/migrations"},
		"routePrefix":   {&cfg.RoutePrefix, "/v1/otp"},
		"db.driver":     {&cfg.DB.Driver, "postgres"},
	}

	for _, field := range defaults {
		if *field.ptr == "" {
			*field.ptr = field.value
		}
	}
}

// validate checks required fields and returns an error if any are missing.
func validate(cfg *Config) error {
	required := map[string]string{
		"db.url": cfg.DB.URL,
	}

	for field, value := range required {
		if value == "" {
			envVar := map[string]string{
				"db.url": "OTP_DB_DSN",
			}
			return fmt.Errorf("%s is required but not set. Please set it in config file or via %s environment variable", field, envVar[field])
		}
	}

	return nil
}

// OpenDB opens a database connection for the OTP service.
func (cfg *Config) OpenDB() (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(cfg.DB.URL), &gorm.Config{})
	if err != nil {
		return nil, fmt.Errorf("otp service: open db: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("otp service: get sql db: %w", err)
	}
	if err := sqlDB.Ping(); err != nil {
		return nil, fmt.Errorf("otp service: ping db: %w", err)
	}

	logrus.Info("otp service: db connected")
	return db, nil
}


