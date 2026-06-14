package data

import "time"

type (
	Config struct {
		App        AppConfig        `mapstructure:"lifecycle"`
		Server     ServerConfig     `mapstructure:"server"`
		CORS       CORSConfig       `mapstructure:"cors"`
		Database   DatabaseConfig   `mapstructure:"database"`
		Auth       AuthConfig       `mapstructure:"auth"`
		Outbound   OutboundConfig   `mapstructure:"outbound"`
		API        APIConfig        `mapstructure:"api"`
		Swagger    SwaggerConfig    `mapstructure:"swagger"`
		Migration  MigrationConfig  `mapstructure:"migration"`
		Validate   ValidateConfig   `mapstructure:"validate"`
		Pagination PaginationConfig `mapstructure:"pagination"`
		Jobs       JobsConfig       `mapstructure:"jobs"`
	}

	AppConfig struct {
		Name   string `mapstructure:"name"`
		Schema string `mapstructure:"schema"`
		Host   string `mapstructure:"host"`
		Env    string `mapstructure:"env"`
		Domain string `mapstructure:"domain"`
	}

	ServerConfig struct {
		Port     string `mapstructure:"port"`
		Debug    bool   `mapstructure:"debug"`
		TimeZone string `mapstructure:"timezone"`
	}

	CORSConfig struct {
		AllowedOrigins []string `mapstructure:"origins"`
	}

	DatabaseConfig struct {
		Host          string `mapstructure:"host"`
		Port          int    `mapstructure:"port"`
		Name          string `mapstructure:"name"`
		User          string `mapstructure:"user"`
		Password      string `mapstructure:"password"`
		SSLMode       string `mapstructure:"sslmode"`
		EncryptionKey string `mapstructure:"encryptionkey"`
	}

	AuthConfig struct {
		JWTSecret  string           `mapstructure:"jwtsecret"`
		AccessTTL  time.Duration    `mapstructure:"accessttl"`
		RefreshTTL time.Duration    `mapstructure:"refreshttl"`
		Cookie     AuthCookieConfig `mapstructure:"cookie"`
	}

	AuthCookieConfig struct {
		Name     string `mapstructure:"name"`
		Path     string `mapstructure:"path"`
		Domain   string `mapstructure:"domain"`
		Secure   bool   `mapstructure:"secure"`
		HTTPOnly bool   `mapstructure:"httponly"`
		SameSite string `mapstructure:"samesite"`
	}

	OutboundConfig struct {
		AsyncTimeout time.Duration      `mapstructure:"asynctimeout"`
		HTTP         OutboundHTTPConfig `mapstructure:"http"`
	}

	// OutboundHTTPConfig — configuration for outbound HTTP clients.
	// Empty in the template: concrete external-service clients are added as
	// integrations appear (see outbound/http/client).
	OutboundHTTPConfig struct{}

	APIConfig struct {
		Enabled bool `mapstructure:"enabled"`
	}

	SwaggerConfig struct {
		Enabled bool `mapstructure:"enabled"`
	}

	MigrationConfig struct {
		Enabled bool   `mapstructure:"enabled"`
		Dir     string `mapstructure:"dir"`
	}

	ValidateConfig struct {
		AllowedMime []string `mapstructure:"mime"`
	}

	PaginationConfig struct {
		EmptyPage       int `mapstructure:"emptypage"`
		DefaultPage     int `mapstructure:"defaultpage"`
		DefaultPageSize int `mapstructure:"defaultpagesize"`
		MaxPageSize     int `mapstructure:"maxpagesize"`
	}

	JobsConfig struct {
		// Template — the reference template job (see cmd/jobs/template).
		Template TemplateJobConfig `mapstructure:"template"`
	}

	// TemplateJobConfig — settings for the reference dispatch job.
	TemplateJobConfig struct {
		BatchSize   int `mapstructure:"batchsize"`
		MaxAttempts int `mapstructure:"maxattempts"`
	}
)
