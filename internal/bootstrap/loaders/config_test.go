package loaders

import (
	"reflect"
	com "template-service/internal/constants/technical"
	"template-service/internal/constants/technical/config"
	"testing"
	"time"

	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	data "template-service/internal/bootstrap/data"
)

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func requireSet(t *testing.T, k *koanf.Koanf, key string, value any) {
	t.Helper()
	if err := k.Set(key, value); err != nil {
		t.Fatalf("set %s: %v", key, err)
	}
}

// minValidConfig returns a minimally valid Config that passes validateConfig.
func minValidConfig() data.Config {
	return data.Config{
		Pagination: data.PaginationConfig{
			EmptyPage:       0,
			DefaultPage:     1,
			DefaultPageSize: 20,
			MaxPageSize:     100,
		},
	}
}

// ---------------------------------------------------------------------------
// unmarshalConfig — parsing koanf values into structs
// ---------------------------------------------------------------------------

func TestUnmarshalConfig_PrimitivesAndTopLevelSections(t *testing.T) {
	k := koanf.New(".")
	requireSet(t, k, "lifecycle.name", "template")
	requireSet(t, k, "lifecycle.env", "local")
	requireSet(t, k, "server.port", "9090")
	requireSet(t, k, "server.debug", true)
	requireSet(t, k, "server.timezone", "Europe/Moscow")
	requireSet(t, k, "database.host", "db.internal")
	requireSet(t, k, "database.port", 5432)
	requireSet(t, k, "database.name", "template")
	requireSet(t, k, "database.user", "admin")
	requireSet(t, k, "database.password", "secret")
	requireSet(t, k, "database.sslmode", "disable")
	requireSet(t, k, "database.encryptionkey", "aes256key")
	requireSet(t, k, "pagination.emptypage", 0)
	requireSet(t, k, "pagination.defaultpage", 1)
	requireSet(t, k, "pagination.defaultpagesize", 20)
	requireSet(t, k, "pagination.maxpagesize", 100)
	requireSet(t, k, "jobs.template.batchsize", 100)
	requireSet(t, k, "jobs.template.maxattempts", 7)
	requireSet(t, k, "api.enabled", true)
	requireSet(t, k, "migration.enabled", true)
	requireSet(t, k, "migration.dir", "migrations/")

	cfg, err := unmarshalConfig(k)
	require.NoError(t, err)

	assert.Equal(t, "template", cfg.App.Name)
	assert.Equal(t, "local", cfg.App.Env)
	assert.Equal(t, "9090", cfg.Server.Port)
	assert.True(t, cfg.Server.Debug)
	assert.Equal(t, "Europe/Moscow", cfg.Server.TimeZone)
	assert.Equal(t, "db.internal", cfg.Database.Host)
	assert.Equal(t, 5432, cfg.Database.Port)
	assert.Equal(t, "template", cfg.Database.Name)
	assert.Equal(t, "admin", cfg.Database.User)
	assert.Equal(t, "secret", cfg.Database.Password)
	assert.Equal(t, "disable", cfg.Database.SSLMode)
	assert.Equal(t, "aes256key", cfg.Database.EncryptionKey)
	assert.Equal(t, 0, cfg.Pagination.EmptyPage)
	assert.Equal(t, 1, cfg.Pagination.DefaultPage)
	assert.Equal(t, 20, cfg.Pagination.DefaultPageSize)
	assert.Equal(t, 100, cfg.Pagination.MaxPageSize)
	assert.Equal(t, 100, cfg.Jobs.Template.BatchSize)
	assert.Equal(t, 7, cfg.Jobs.Template.MaxAttempts)
	assert.True(t, cfg.API.Enabled)
	assert.True(t, cfg.Migration.Enabled)
	assert.Equal(t, "migrations/", cfg.Migration.Dir)
}

func TestUnmarshalConfig_AuthConfig(t *testing.T) {
	k := koanf.New(".")
	requireSet(t, k, "auth.jwtsecret", "my-secret")
	requireSet(t, k, "auth.accessttl", "30m")
	requireSet(t, k, "auth.refreshttl", "720h")
	requireSet(t, k, "auth.cookie.name", "session")
	requireSet(t, k, "auth.cookie.path", "/")
	requireSet(t, k, "auth.cookie.domain", "example.com")
	requireSet(t, k, "auth.cookie.secure", true)
	requireSet(t, k, "auth.cookie.httponly", true)
	requireSet(t, k, "auth.cookie.samesite", "Strict")

	cfg, err := unmarshalConfig(k)
	require.NoError(t, err)

	assert.Equal(t, "my-secret", cfg.Auth.JWTSecret)
	assert.Equal(t, 30*time.Minute, cfg.Auth.AccessTTL)
	assert.Equal(t, 720*time.Hour, cfg.Auth.RefreshTTL)
	assert.Equal(t, "session", cfg.Auth.Cookie.Name)
	assert.Equal(t, "/", cfg.Auth.Cookie.Path)
	assert.Equal(t, "example.com", cfg.Auth.Cookie.Domain)
	assert.True(t, cfg.Auth.Cookie.Secure)
	assert.True(t, cfg.Auth.Cookie.HTTPOnly)
	assert.Equal(t, "Strict", cfg.Auth.Cookie.SameSite)
}

func TestUnmarshalConfig_CORSOrigins(t *testing.T) {
	k := koanf.New(".")
	requireSet(t, k, "cors.origins", "https://app.example.com,https://admin.example.com")

	cfg, err := unmarshalConfig(k)
	require.NoError(t, err)

	assert.Equal(t, []string{"https://app.example.com", "https://admin.example.com"}, cfg.CORS.AllowedOrigins)
}

func TestUnmarshalConfig_ValidateMimeTypes(t *testing.T) {
	k := koanf.New(".")
	requireSet(t, k, "validate.mime", "image/jpeg,image/png,application/pdf")

	cfg, err := unmarshalConfig(k)
	require.NoError(t, err)

	assert.Equal(t, []string{"image/jpeg", "image/png", "application/pdf"}, cfg.Validate.AllowedMime)
}

func TestUnmarshalConfig_OutboundAsyncTimeout(t *testing.T) {
	k := koanf.New(".")
	requireSet(t, k, "outbound.asynctimeout", "3s")

	cfg, err := unmarshalConfig(k)
	require.NoError(t, err)

	assert.Equal(t, 3*time.Second, cfg.Outbound.AsyncTimeout)
}

func TestUnmarshalConfig_EmptyKoanf_ReturnsZeroConfig(t *testing.T) {
	k := koanf.New(".")

	cfg, err := unmarshalConfig(k)
	require.NoError(t, err)

	assert.Equal(t, data.Config{}, cfg)
}

// ---------------------------------------------------------------------------
// applyDefaults
// ---------------------------------------------------------------------------

func TestApplyDefaults_SetsPaginationDefaults(t *testing.T) {
	k := koanf.New(".")
	cfg := data.Config{}

	applyDefaults(k, &cfg)

	assert.Equal(t, com.EmptyPage, cfg.Pagination.EmptyPage)
	assert.Equal(t, com.DefaultPage, cfg.Pagination.DefaultPage)
	assert.Equal(t, com.DefaultPageSize, cfg.Pagination.DefaultPageSize)
	assert.Equal(t, com.MaxPageSize, cfg.Pagination.MaxPageSize)
}

func TestApplyDefaults_PreservesPaginationWhenSet(t *testing.T) {
	k := koanf.New(".")
	requireSet(t, k, config.ConfigKeyPaginationDefaultPage, 2)
	requireSet(t, k, config.ConfigKeyPaginationDefaultPageSize, 50)
	requireSet(t, k, config.ConfigKeyPaginationMaxPageSize, 200)
	cfg := data.Config{
		Pagination: data.PaginationConfig{
			EmptyPage:       0,
			DefaultPage:     2,
			DefaultPageSize: 50,
			MaxPageSize:     200,
		},
	}

	applyDefaults(k, &cfg)

	assert.Equal(t, 2, cfg.Pagination.DefaultPage)
	assert.Equal(t, 50, cfg.Pagination.DefaultPageSize)
	assert.Equal(t, 200, cfg.Pagination.MaxPageSize)
}

func TestApplyDefaults_FixesDefaultPageWhenBelowOrEqualEmptyPage(t *testing.T) {
	k := koanf.New(".")
	cfg := data.Config{
		Pagination: data.PaginationConfig{
			EmptyPage:   0,
			DefaultPage: 0,
		},
	}

	applyDefaults(k, &cfg)

	assert.Equal(t, com.DefaultPage, cfg.Pagination.DefaultPage)
}

// ---------------------------------------------------------------------------
// validateConfig
// ---------------------------------------------------------------------------

func TestValidateConfig_ValidConfigPasses(t *testing.T) {
	err := validateConfig(minValidConfig())
	assert.NoError(t, err)
}

func TestValidateConfig_RejectsDefaultPageLTEEmptyPage(t *testing.T) {
	cfg := minValidConfig()
	cfg.Pagination.EmptyPage = 0
	cfg.Pagination.DefaultPage = 0

	err := validateConfig(cfg)

	assert.Error(t, err)
}

func TestValidateConfig_RejectsDefaultPageSizeZero(t *testing.T) {
	cfg := minValidConfig()
	cfg.Pagination.DefaultPageSize = 0

	err := validateConfig(cfg)

	assert.EqualError(t, err, "pagination.defaultpagesize must be > 0")
}

func TestValidateConfig_RejectsMaxPageSizeZero(t *testing.T) {
	cfg := minValidConfig()
	cfg.Pagination.MaxPageSize = 0

	err := validateConfig(cfg)

	assert.EqualError(t, err, "pagination.maxpagesize must be > 0")
}

func TestValidateConfig_RejectsDefaultPageSizeGreaterThanMax(t *testing.T) {
	cfg := minValidConfig()
	cfg.Pagination.DefaultPageSize = 101
	cfg.Pagination.MaxPageSize = 100

	err := validateConfig(cfg)

	assert.Error(t, err)
}

func TestStringToDurationSliceHook_FromCommaString(t *testing.T) {
	hook := stringToDurationSliceHookFunc(",")
	fn := hook.(func(reflect.Type, reflect.Type, any) (any, error))

	src := reflect.TypeOf("")
	dst := reflect.TypeOf([]time.Duration{})

	result, err := fn(src, dst, "10s,20s,40s")

	require.NoError(t, err)
	assert.Equal(t, []time.Duration{10 * time.Second, 20 * time.Second, 40 * time.Second}, result)
}

func TestStringToDurationSliceHook_FromInterfaceSlice(t *testing.T) {
	hook := stringToDurationSliceHookFunc(",")
	fn := hook.(func(reflect.Type, reflect.Type, any) (any, error))

	input := []interface{}{"10s", "20s", "40s"}
	src := reflect.TypeOf(input)
	dst := reflect.TypeOf([]time.Duration{})

	result, err := fn(src, dst, input)

	require.NoError(t, err)
	assert.Equal(t, []time.Duration{10 * time.Second, 20 * time.Second, 40 * time.Second}, result)
}

func TestStringToDurationSliceHook_EmptyStringReturnsEmptySlice(t *testing.T) {
	hook := stringToDurationSliceHookFunc(",")
	fn := hook.(func(reflect.Type, reflect.Type, any) (any, error))

	src := reflect.TypeOf("")
	dst := reflect.TypeOf([]time.Duration{})

	result, err := fn(src, dst, "")

	require.NoError(t, err)
	assert.Equal(t, []time.Duration{}, result)
}

func TestStringToDurationSliceHook_InvalidDurationReturnsError(t *testing.T) {
	hook := stringToDurationSliceHookFunc(",")
	fn := hook.(func(reflect.Type, reflect.Type, any) (any, error))

	src := reflect.TypeOf("")
	dst := reflect.TypeOf([]time.Duration{})

	_, err := fn(src, dst, "10s,notaduration,40s")

	assert.Error(t, err)
}

func TestStringToDurationSliceHook_SingleElement(t *testing.T) {
	hook := stringToDurationSliceHookFunc(",")
	fn := hook.(func(reflect.Type, reflect.Type, any) (any, error))

	src := reflect.TypeOf("")
	dst := reflect.TypeOf([]time.Duration{})

	result, err := fn(src, dst, "5m")

	require.NoError(t, err)
	assert.Equal(t, []time.Duration{5 * time.Minute}, result)
}

func TestStringToDurationSliceHook_WithWhitespace(t *testing.T) {
	hook := stringToDurationSliceHookFunc(",")
	fn := hook.(func(reflect.Type, reflect.Type, any) (any, error))

	src := reflect.TypeOf("")
	dst := reflect.TypeOf([]time.Duration{})

	result, err := fn(src, dst, "1s, 2s, 3s")

	require.NoError(t, err)
	assert.Equal(t, []time.Duration{time.Second, 2 * time.Second, 3 * time.Second}, result)
}

func TestStringToDurationSliceHook_NoOpForNonDurationSliceTarget(t *testing.T) {
	hook := stringToDurationSliceHookFunc(",")
	fn := hook.(func(reflect.Type, reflect.Type, any) (any, error))

	src := reflect.TypeOf("")
	dst := reflect.TypeOf([]string{})

	data, err := fn(src, dst, "a,b,c")

	require.NoError(t, err)
	assert.Equal(t, "a,b,c", data)
}

func TestStringToDurationSliceHook_NoOpForUnrelatedSourceKind(t *testing.T) {
	hook := stringToDurationSliceHookFunc(",")
	fn := hook.(func(reflect.Type, reflect.Type, any) (any, error))

	src := reflect.TypeOf(42)
	dst := reflect.TypeOf([]time.Duration{})

	data, err := fn(src, dst, 42)

	require.NoError(t, err)
	assert.Equal(t, 42, data)
}
