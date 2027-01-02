# NLDA Configuration

## 1. Overview

NLDA uses environment-based configuration to control database access, logging, query execution, and LLM provider integration.

Configuration is loaded during application initialization by the configuration package.

The bootstrap container uses the resulting configuration to initialize the application's dependencies.

## 2. Environment Variables and Defaults

The following table describes the actual defaults and validation rules implemented by `config.Load()`.

| Variable | Default | Validation |
|---|---|---|
| `NLDA_LOG_LEVEL` | `INFO` | Must be DEBUG, ERROR, INFO, or WARN. |
| `NLDA_DB_PATH` | `data/northwind.db` | Converted to an absolute path. |
| `NLDA_QUERY_TIMEOUT` | `10s` | Must be a positive duration. |
| `NLDA_QUERY_MAX_ROWS` | `1000` | Must be a positive integer. |
| `NLDA_QUERY_LIMIT` | `min(15, MaxRows)` | Must be positive and not exceed MaxRows. |
| `NLDA_LLM_PROVIDER` | Empty | Read as a string; provider validation occurs during provider initialization. |
| `NLDA_LLM_API_KEY` | Empty | Read as a string. |
| `NLDA_LLM_MODEL` | Empty | Read as a string. |
| `NLDA_LLM_MAX_TOKENS` | `1024` | Must be a positive integer. |

### 2.1 Default Query Limit

The default query limit is calculated using:

```go
defaultLimit := min(15, maxRows)
```

This ensures that the default page size does not exceed the configured maximum number of rows.

For example, if `NLDA_QUERY_MAX_ROWS` is configured as `10`, the default query limit becomes `10`.

### 2.2 Invalid Configuration Values

Numeric and logging configuration values are parsed and validated during configuration loading.

If a value cannot be parsed or does not satisfy its validation rule:

1. The invalid value is rejected.
2. The corresponding default value is used.
3. A warning is added to the `Config.Warnings` collection.

For example:

```text
Invalid environment variable NLDA_QUERY_MAX_ROWS="0".
Using default value: 1000
```

Warnings are returned as part of the configuration object. The bootstrap container is responsible for logging them.

### 2.3 LLM Configuration Validation

LLM provider, model, and API key values are read as trimmed strings.

Provider-specific validation and initialization are handled by the LLM bootstrap factory rather than by `config.Load()`.

## 3. Example Configuration

Example `.env` configuration:

```env
NLDA_LOG_LEVEL=INFO

NLDA_DB_PATH=./data/northwind.db

NLDA_QUERY_TIMEOUT=10s
NLDA_QUERY_LIMIT=15
NLDA_QUERY_MAX_ROWS=1000

NLDA_LLM_PROVIDER=ollama
NLDA_LLM_MODEL=qwen2.5-coder:3b
NLDA_LLM_MAX_TOKENS=1024
NLDA_LLM_API_KEY=
```

The values shown are explicit configuration values matching the current application defaults.

## 3. Example Configuration

Example `.env` configuration for local Ollama:

```env
NLDA_LOG_LEVEL=info

NLDA_DB_PATH=./data/northwind.db

NLDA_QUERY_TIMEOUT=30s
NLDA_QUERY_LIMIT=100
NLDA_QUERY_MAX_ROWS=5000

NLDA_LLM_PROVIDER=ollama
NLDA_LLM_MODEL=qwen2.5-coder:3b
NLDA_LLM_MAX_TOKENS=1024
NLDA_LLM_API_KEY=
```

The values above are an example configuration, not a specification of all application defaults.

## 4. LLM Provider Configuration

NLDA uses an LLM provider abstraction so that application services do not depend on a specific provider implementation.

Provider selection and initialization are handled by the bootstrap LLM factory.

### 4.1 Ollama

Ollama provides local model execution.

Example:

```env
NLDA_LLM_PROVIDER=ollama
NLDA_LLM_MODEL=qwen2.5-coder:3b
NLDA_LLM_MAX_TOKENS=1024
NLDA_LLM_API_KEY=
```

The Ollama service must be available and the configured model must be installed locally.

### 4.2 Anthropic

Anthropic requires a valid API key and a supported model identifier.

Example:

```env
NLDA_LLM_PROVIDER=anthropic
NLDA_LLM_API_KEY=your_api_key
NLDA_LLM_MODEL=your_model
NLDA_LLM_MAX_TOKENS=1024
```

Do not commit real API keys to source control.

### 4.3 Unavailable Provider

When a usable provider cannot be initialized because the required configuration is missing or invalid, NLDA can use an unavailable provider implementation.

The application records a configuration warning through its logger.

Natural-language SQL generation cannot succeed until a usable provider is configured.

### 4.4 OpenAI

An OpenAI adapter directory exists in the project, but the provider integration is not currently implemented.

## 5. Configuration and Bootstrap

Configuration is loaded before the application dependencies are initialized.

The bootstrap process is responsible for:

1. Loading application configuration.
2. Initializing the logger.
3. Recording configuration warnings.
4. Opening the SQLite database.
5. Initializing the selected LLM provider.
6. Creating application services.
7. Initializing the MCP server.

This centralizes dependency construction and keeps configuration concerns outside individual application services.

## 6. Security Considerations

- Do not commit API keys or other secrets to source control.
- Keep the SQLite database accessible only to the application processes that require it.
- Database query execution is restricted to read-only operations.
- Configure query timeouts and maximum result sizes to limit resource consumption.
- Use environment variables or an appropriate secrets-management mechanism for sensitive configuration.

## 7. Troubleshooting

### LLM provider is not configured

If NLDA reports:

```text
LLM provider is not configured
```

check:

- `NLDA_LLM_PROVIDER`
- `NLDA_LLM_MODEL`
- `NLDA_LLM_API_KEY`, when required by the provider.

For Ollama, also verify that the local Ollama service is running and that the configured model is available.

### SQLite database cannot be opened

Check:

- `NLDA_DB_PATH`.
- Whether the database file exists.
- Whether the application has permission to read the file.

### Query execution fails

Check:

- SQL syntax.
- Read-only query restrictions.
- Query timeout configuration.
- Query limit and offset values.

---

**Configuration status:** Environment-based configuration, SQLite settings, logging, query limits, and LLM provider selection are implemented. Provider-specific settings should be kept aligned with the corresponding adapter implementation.