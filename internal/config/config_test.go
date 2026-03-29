package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var allConfigKeys = []string{
	"COHERE_API_KEY",
	"COHERE_API_KEY_FILE",
	"COHERE_EMBED_MODEL",
	"COHERE_EMBED_MODEL_FILE",
	"COHERE_RERANK_MODEL",
	"COHERE_RERANK_MODEL_FILE",
	"PINECONE_API_KEY",
	"PINECONE_API_KEY_FILE",
	"PINECONE_INDEX_HOST",
	"PINECONE_INDEX_HOST_FILE",
	"PINECONE_NAMESPACE",
	"PINECONE_NAMESPACE_FILE",
	"POSTGRES_HOST",
	"POSTGRES_HOST_FILE",
	"POSTGRES_PORT",
	"POSTGRES_PORT_FILE",
	"POSTGRES_DATABASE",
	"POSTGRES_DATABASE_FILE",
	"POSTGRES_USER",
	"POSTGRES_USER_FILE",
	"POSTGRES_PASSWORD",
	"POSTGRES_PASSWORD_FILE",
	"POSTGRES_SSLMODE",
	"POSTGRES_SSLMODE_FILE",
	"RETENTION_DAYS",
	"RETENTION_DAYS_FILE",
}

func TestReadSecretPrefersFileAndTrimsWhitespace(t *testing.T) {
	clearConfigEnv(t)

	secretPath := writeSecretFile(t, "cohere-key", " file-secret\n")
	t.Setenv("COHERE_API_KEY_FILE", secretPath)
	t.Setenv("COHERE_API_KEY", "env-secret")

	value, err := readSecret("COHERE_API_KEY")
	if err != nil {
		t.Fatalf("readSecret returned unexpected error: %v", err)
	}

	if value != "file-secret" {
		t.Fatalf("expected secret from file, got %q", value)
	}
}

func TestReadSecretMissingValue(t *testing.T) {
	clearConfigEnv(t)

	_, err := readSecret("COHERE_API_KEY")
	if err == nil {
		t.Fatalf("expected error for missing secret")
	}

	if !strings.Contains(err.Error(), "COHERE_API_KEY is required") {
		t.Fatalf("expected actionable error, got %q", err)
	}
}

func TestLoadSuccessWithDefaultsAndFileSecrets(t *testing.T) {
	clearConfigEnv(t)
	setRequiredConfigValues(t)

	postgresSecretPath := writeSecretFile(t, "pg-password", "postgres-pass\n")
	t.Setenv("POSTGRES_PASSWORD_FILE", postgresSecretPath)
	t.Setenv("POSTGRES_PASSWORD", "ignored-env-password")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load returned unexpected error: %v", err)
	}

	if cfg.Cohere.EmbedModel != defaultEmbedModel {
		t.Fatalf("expected default embed model %q, got %q", defaultEmbedModel, cfg.Cohere.EmbedModel)
	}

	if cfg.Cohere.RerankModel != defaultRerankModel {
		t.Fatalf("expected default rerank model %q, got %q", defaultRerankModel, cfg.Cohere.RerankModel)
	}

	if cfg.Pinecone.Namespace != defaultPineconeNamespace {
		t.Fatalf("expected default namespace %q, got %q", defaultPineconeNamespace, cfg.Pinecone.Namespace)
	}

	if cfg.Postgres.Port != defaultPostgresPort {
		t.Fatalf("expected default postgres port %d, got %d", defaultPostgresPort, cfg.Postgres.Port)
	}

	if cfg.Postgres.SSLMode != defaultPostgresSSLMode {
		t.Fatalf("expected default sslmode %q, got %q", defaultPostgresSSLMode, cfg.Postgres.SSLMode)
	}

	if cfg.RetentionDays != defaultRetentionDays {
		t.Fatalf("expected default retention %d, got %d", defaultRetentionDays, cfg.RetentionDays)
	}

	if cfg.Postgres.Password != "postgres-pass" {
		t.Fatalf("expected password from file, got %q", cfg.Postgres.Password)
	}
}

func TestLoadReturnsValidationErrorsForMissingRequiredValues(t *testing.T) {
	clearConfigEnv(t)

	_, err := Load()
	if err == nil {
		t.Fatalf("expected validation error")
	}

	for _, key := range []string{
		"COHERE_API_KEY",
		"PINECONE_API_KEY",
		"PINECONE_INDEX_HOST",
		"POSTGRES_HOST",
		"POSTGRES_DATABASE",
		"POSTGRES_USER",
		"POSTGRES_PASSWORD",
	} {
		if !strings.Contains(err.Error(), key) {
			t.Fatalf("expected error to mention %s, got %q", key, err)
		}
	}
}

func TestLoadRejectsInvalidIntegers(t *testing.T) {
	clearConfigEnv(t)
	setRequiredConfigValues(t)
	t.Setenv("POSTGRES_PORT", "not-a-number")
	t.Setenv("RETENTION_DAYS", "0")

	_, err := Load()
	if err == nil {
		t.Fatalf("expected integer validation error")
	}

	if !strings.Contains(err.Error(), "POSTGRES_PORT must be a whole number") {
		t.Fatalf("expected postgres port validation error, got %q", err)
	}

	if !strings.Contains(err.Error(), "RETENTION_DAYS must be greater than zero") {
		t.Fatalf("expected retention validation error, got %q", err)
	}
}

func clearConfigEnv(t *testing.T) {
	t.Helper()

	for _, key := range allConfigKeys {
		t.Setenv(key, "")
	}
}

func setRequiredConfigValues(t *testing.T) {
	t.Helper()

	t.Setenv("COHERE_API_KEY", "cohere-key")
	t.Setenv("PINECONE_API_KEY", "pinecone-key")
	t.Setenv("PINECONE_INDEX_HOST", "index-host")
	t.Setenv("POSTGRES_HOST", "localhost")
	t.Setenv("POSTGRES_DATABASE", "lazy_reader")
	t.Setenv("POSTGRES_USER", "lazy_user")
	t.Setenv("POSTGRES_PASSWORD", "postgres-password")
}

func writeSecretFile(t *testing.T, name, value string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
		t.Fatalf("failed to write secret file: %v", err)
	}

	return path
}
