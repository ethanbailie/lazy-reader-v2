# Configuration and Secrets

Lazy Reader v2 loads configuration in one place through `internal/config.Load()`.

## Resolution Order

For every key, values are resolved in this order:

1. `<KEY>_FILE` file content
2. `<KEY>` environment value
3. startup validation error (required keys only)

When a `*_FILE` variable is used, file content is trimmed so trailing newlines from Docker/Kubernetes secrets do not break startup.

## Required Keys

- `COHERE_API_KEY`
- `PINECONE_API_KEY`
- `PINECONE_INDEX_HOST`
- `POSTGRES_HOST`
- `POSTGRES_DATABASE`
- `POSTGRES_USER`
- `POSTGRES_PASSWORD`

## Optional Keys and Defaults

- `COHERE_EMBED_MODEL=embed-v4.0`
- `COHERE_RERANK_MODEL=rerank-v3.5`
- `PINECONE_NAMESPACE=lazy-reader-v2`
- `POSTGRES_PORT=5432`
- `POSTGRES_SSLMODE=disable`
- `RETENTION_DAYS=30`

## Local Development

Export values in your shell before running, for example:

```bash
set -a
source .env
set +a
go run .
```

Or export directly:

```bash
export COHERE_API_KEY=replace-with-cohere-api-key
export PINECONE_API_KEY=replace-with-pinecone-api-key
export PINECONE_INDEX_HOST=replace-with-pinecone-index-host
export POSTGRES_HOST=localhost
export POSTGRES_DATABASE=lazy_reader
export POSTGRES_USER=lazy_reader
export POSTGRES_PASSWORD=replace-with-postgres-password
go run .
```

## Container/Orchestrated Runtime

Use mounted secret files and point `*_FILE` variables to those files.

```bash
COHERE_API_KEY_FILE=/run/secrets/cohere_api_key
PINECONE_API_KEY_FILE=/run/secrets/pinecone_api_key
POSTGRES_PASSWORD_FILE=/run/secrets/postgres_password
```

This keeps secret values out of image layers and compose manifests.
