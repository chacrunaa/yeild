package loaders

import (
	"fmt"
	"log"
	"os"
	"reflect"
	"strings"
	"template-service/internal/constants/business/runtime"
	com "template-service/internal/constants/technical"
	"template-service/internal/constants/technical/config"
	message2 "template-service/internal/constants/technical/system/message"
	"time"

	data "template-service/internal/bootstrap/data"

	"github.com/go-viper/mapstructure/v2"
	"github.com/joho/godotenv"
	"github.com/knadh/koanf/providers/env"
	"github.com/knadh/koanf/v2"
)

// LoadConfig loads the application configuration.
// Uses environment variables with the APP_ prefix.
// In non-production environments it additionally loads a .env file.
func LoadConfig() (data.Config, error) {
	log.Println(message2.ConfigLoadStarted)

	appEnv := detectEnv()
	log.Printf(message2.ConfigEnvDetectedFmt+"\n", appEnv)

	loadDotEnv(appEnv)

	k, err := loadFromEnv()
	if err != nil {
		log.Printf(message2.ConfigEnvLoadErrFmt+"\n", err)
		return data.Config{}, err
	}

	cfg, err := unmarshalConfig(k)
	if err != nil {
		log.Printf(message2.ConfigParseErrFmt+"\n", err)
		return data.Config{}, err
	}

	applyDefaults(k, &cfg)

	if err := validateConfig(cfg); err != nil {
		log.Printf(message2.ConfigValidateErrFmt+"\n", err)
		return data.Config{}, err
	}

	log.Println(message2.ConfigLoaded)
	return cfg, nil
}

// detectEnv determines the current application environment.
// Reads APP_LIFECYCLE_ENV from system variables (before loading .env).
// If the variable is not set, the value "local" is used.
func detectEnv() string {
	if e := os.Getenv(config.EnvConfigLifecycleKey); e != "" {
		log.Printf(message2.ConfigEnvFoundFmt+"\n", config.EnvConfigLifecycleKey, e)
		return e
	}

	log.Printf(message2.ConfigEnvDefaultedFmt+"\n", config.EnvConfigLifecycleKey, config.EnvLocal)
	return config.EnvLocal
}

// loadDotEnv loads the .env file into the environment variables.
// In the production environment the .env file is ignored.
func loadDotEnv(appEnv string) {
	if appEnv == config.EnvProd {
		log.Printf(message2.ConfigDotEnvSkippedFmt+"\n", config.EnvProd, config.DotEnvFileName)
		return
	}

	if err := godotenv.Load(config.DotEnvFileName); err == nil {
		log.Printf(message2.ConfigDotEnvLoadedFmt+"\n", config.DotEnvFileName)
	} else {
		log.Printf(message2.ConfigDotEnvMissingFmt+"\n", config.DotEnvFileName)
	}
}

// loadFromEnv loads environment variables into koanf.
//
// Naming convention: APP_<SECTION>_<FIELD>
// Field names within a single level must not contain underscores.
// Loads only variables with the APP_ prefix,
// which excludes system environment variables from the configuration.
func loadFromEnv() (*koanf.Koanf, error) {
	log.Println(message2.ConfigEnvLoading)

	k := koanf.New(".")
	if err := k.Load(
		env.Provider(config.EnvPrefix, config.ConfigKeyDelimiter, func(s string) string {
			return strings.ToLower(
				strings.ReplaceAll(
					strings.TrimPrefix(s, config.EnvPrefix),
					config.EnvNameDelimiter,
					config.ConfigKeyDelimiter,
				),
			)
		}),
		nil,
	); err != nil {
		return nil, fmt.Errorf(message2.ConfigLoadFromEnvFailedFmt, err)
	}

	log.Println(message2.ConfigEnvLoaded)
	return k, nil
}

// unmarshalConfig parses koanf values into the Config struct.
// Uses the mapstructure tag.
func unmarshalConfig(k *koanf.Koanf) (data.Config, error) {
	log.Println(message2.ConfigParsing)

	var cfg data.Config
	if err := k.UnmarshalWithConf("", &cfg, koanf.UnmarshalConf{
		Tag: "mapstructure",
		DecoderConfig: &mapstructure.DecoderConfig{
			DecodeHook: mapstructure.ComposeDecodeHookFunc(
				stringToDurationSliceHookFunc(","),
				mapstructure.StringToSliceHookFunc(","),
				mapstructure.StringToTimeDurationHookFunc(),
			),
			WeaklyTypedInput: true,
		},
	}); err != nil {
		return data.Config{}, fmt.Errorf(message2.ConfigUnmarshalFailedFmt, err)
	}

	log.Println(message2.ConfigParsed)
	return cfg, nil
}

func applyDefaults(k *koanf.Koanf, cfg *data.Config) {
	if !k.Exists(config.ConfigKeyServerPort) || cfg.Server.Port == "" {
		cfg.Server.Port = config.DefaultServerPort
	}

	if cfg.Jobs.Template.BatchSize <= 0 {
		cfg.Jobs.Template.BatchSize = runtime.DefaultTemplateBatchSize
	}

	if cfg.Jobs.Template.MaxAttempts <= 0 {
		cfg.Jobs.Template.MaxAttempts = runtime.DefaultTemplateMaxAttempts
	}

	if !k.Exists(config.ConfigKeyPaginationEmptyPage) {
		cfg.Pagination.EmptyPage = com.EmptyPage
	}

	if !k.Exists(config.ConfigKeyPaginationDefaultPage) || cfg.Pagination.DefaultPage <= 0 {
		cfg.Pagination.DefaultPage = com.DefaultPage
	}

	if !k.Exists(config.ConfigKeyPaginationDefaultPageSize) || cfg.Pagination.DefaultPageSize <= 0 {
		cfg.Pagination.DefaultPageSize = com.DefaultPageSize
	}

	if !k.Exists(config.ConfigKeyPaginationMaxPageSize) || cfg.Pagination.MaxPageSize <= 0 {
		cfg.Pagination.MaxPageSize = com.MaxPageSize
	}

	if cfg.Pagination.DefaultPage <= cfg.Pagination.EmptyPage {
		cfg.Pagination.DefaultPage = com.DefaultPage
	}
}

// validateConfig checks the required runtime configuration parameters.
func validateConfig(cfg data.Config) error {
	if cfg.Pagination.DefaultPage <= cfg.Pagination.EmptyPage {
		return fmt.Errorf(message2.ConfigValidationMustBeGreaterFmt, config.ConfigKeyPaginationDefaultPage, config.ConfigKeyPaginationEmptyPage)
	}

	if cfg.Pagination.DefaultPageSize <= 0 {
		return fmt.Errorf(message2.ConfigValidationMustBePositiveFmt, config.ConfigKeyPaginationDefaultPageSize)
	}

	if cfg.Pagination.MaxPageSize <= 0 {
		return fmt.Errorf(message2.ConfigValidationMustBePositiveFmt, config.ConfigKeyPaginationMaxPageSize)
	}

	if cfg.Pagination.DefaultPageSize > cfg.Pagination.MaxPageSize {
		return fmt.Errorf(message2.ConfigValidationMustBeLTEFmt, config.ConfigKeyPaginationDefaultPageSize, config.ConfigKeyPaginationMaxPageSize)
	}

	return nil
}

func stringToDurationSliceHookFunc(sep string) mapstructure.DecodeHookFunc {
	durationSliceType := reflect.TypeOf([]time.Duration{})
	return func(f reflect.Type, t reflect.Type, data any) (any, error) {
		if t != durationSliceType {
			return data, nil
		}
		var parts []string
		switch f.Kind() {
		case reflect.String:
			raw := data.(string)
			if raw == "" {
				return []time.Duration{}, nil
			}
			parts = strings.Split(raw, sep)
		case reflect.Slice:
			rv := reflect.ValueOf(data)
			for i := range rv.Len() {
				parts = append(parts, fmt.Sprintf("%v", rv.Index(i).Interface()))
			}
		default:
			return data, nil
		}
		result := make([]time.Duration, 0, len(parts))
		for _, p := range parts {
			d, err := time.ParseDuration(strings.TrimSpace(p))
			if err != nil {
				return nil, err
			}
			result = append(result, d)
		}
		return result, nil
	}
}
