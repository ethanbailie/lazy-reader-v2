package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

const (
	defaultEmbedModel  = "embed-v4.0"
	defaultRerankModel = "rerank-v3.5"

	defaultPineconeNamespace = "lazy-reader-v2"

	defaultPostgresPort    = 5432
	defaultPostgresSSLMode = "disable"

	defaultRetentionDays = 30
)

type Config struct {
	Cohere        CohereConfig
	Pinecone      PineconeConfig
	Postgres      PostgresConfig
	RetentionDays int
}

type CohereConfig struct {
	APIKey      string
	EmbedModel  string
	RerankModel string
}

type PineconeConfig struct {
	APIKey    string
	IndexHost string
	Namespace string
}

type PostgresConfig struct {
	Host     string
	Port     int
	Database string
	User     string
	Password string
	SSLMode  string
}

// Load resolves all runtime configuration and validates required settings.
func Load() (Config, error) {
	cfg := Config{}
	var errs []error
	var err error

	if cfg.Cohere.APIKey, err = readSecret("COHERE_API_KEY"); err != nil {
		errs = append(errs, err)
	}

	if cfg.Cohere.EmbedModel, err = readOptional("COHERE_EMBED_MODEL", defaultEmbedModel); err != nil {
		errs = append(errs, err)
	}

	if cfg.Cohere.RerankModel, err = readOptional("COHERE_RERANK_MODEL", defaultRerankModel); err != nil {
		errs = append(errs, err)
	}

	if cfg.Pinecone.APIKey, err = readSecret("PINECONE_API_KEY"); err != nil {
		errs = append(errs, err)
	}

	if cfg.Pinecone.IndexHost, err = readRequired("PINECONE_INDEX_HOST"); err != nil {
		errs = append(errs, err)
	}

	if cfg.Pinecone.Namespace, err = readOptional("PINECONE_NAMESPACE", defaultPineconeNamespace); err != nil {
		errs = append(errs, err)
	}

	if cfg.Postgres.Host, err = readRequired("POSTGRES_HOST"); err != nil {
		errs = append(errs, err)
	}

	if cfg.Postgres.Port, err = readInt("POSTGRES_PORT", defaultPostgresPort); err != nil {
		errs = append(errs, err)
	}

	if cfg.Postgres.Database, err = readRequired("POSTGRES_DATABASE"); err != nil {
		errs = append(errs, err)
	}

	if cfg.Postgres.User, err = readRequired("POSTGRES_USER"); err != nil {
		errs = append(errs, err)
	}

	if cfg.Postgres.Password, err = readSecret("POSTGRES_PASSWORD"); err != nil {
		errs = append(errs, err)
	}

	if cfg.Postgres.SSLMode, err = readOptional("POSTGRES_SSLMODE", defaultPostgresSSLMode); err != nil {
		errs = append(errs, err)
	}

	if cfg.RetentionDays, err = readInt("RETENTION_DAYS", defaultRetentionDays); err != nil {
		errs = append(errs, err)
	}

	if len(errs) > 0 {
		return Config{}, fmt.Errorf("invalid configuration: %w", errors.Join(errs...))
	}

	return cfg, nil
}

func readSecret(key string) (string, error) {
	fileKey := key + "_FILE"
	if filePath := strings.TrimSpace(os.Getenv(fileKey)); filePath != "" {
		content, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("failed to read %s: %w", fileKey, err)
		}

		value := strings.TrimSpace(string(content))
		if value == "" {
			return "", fmt.Errorf("%s points to an empty secret file", fileKey)
		}

		return value, nil
	}

	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return "", fmt.Errorf("%s is required (set %s or %s)", key, key, fileKey)
	}

	return value, nil
}

func readRequired(key string) (string, error) {
	value, err := readValue(key)
	if err != nil {
		return "", err
	}

	if value == "" {
		fileKey := key + "_FILE"
		return "", fmt.Errorf("%s is required (set %s or %s)", key, key, fileKey)
	}

	return value, nil
}

func readOptional(key, fallback string) (string, error) {
	value, err := readValue(key)
	if err != nil {
		return "", err
	}

	if value == "" {
		return fallback, nil
	}

	return value, nil
}

func readInt(key string, fallback int) (int, error) {
	raw, err := readValue(key)
	if err != nil {
		return 0, err
	}

	if raw == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a whole number", key)
	}

	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}

	return parsed, nil
}

func readValue(key string) (string, error) {
	fileKey := key + "_FILE"
	if filePath := strings.TrimSpace(os.Getenv(fileKey)); filePath != "" {
		content, err := os.ReadFile(filePath)
		if err != nil {
			return "", fmt.Errorf("failed to read %s: %w", fileKey, err)
		}

		return strings.TrimSpace(string(content)), nil
	}

	return strings.TrimSpace(os.Getenv(key)), nil
}
