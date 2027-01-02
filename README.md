# NLDA — Northwind Language Database Assistant

NLDA is a Go-based MCP (Model Context Protocol) server that allows AI assistants to explore and query the Northwind SQLite database using natural language.

It provides database schema discovery, relationship inspection, read-only SQL execution, and natural-language-to-SQL capabilities.

## Features

- **Database discovery:** List database tables and views.
- **Schema inspection:** Retrieve database schemas, table details, columns, and relationships.
- **Natural language queries:** Translate natural language questions into SQL using an LLM provider.
- **Read-only SQL execution:** Execute validated `SELECT` and `WITH` queries.
- **Pagination:** Retrieve query results using configurable limits and offsets.
- **Business context:** Use a business glossary to improve SQL generation and interpretation.
- **Provider abstraction:** Support different LLM providers through a common application interface.

## Architecture

NLDA follows Clean Architecture principles, separating application logic from infrastructure and external integrations.

The main components are:

- **Inbound adapter:** MCP server exposing database capabilities to MCP clients.
- **Application layer:** Database services, query execution, and NL2SQL orchestration.
- **Domain layer:** Core database and query models.
- **Outbound adapters:** SQLite repository and LLM provider integrations.
- **Bootstrap:** Dependency injection and application initialization.

The application core is designed to support additional inbound interfaces, including an independent HTTP API or web application.

For more details, see [Architecture](docs/architecture.md).

## Requirements

- Go 1.27.5+
- SQLite
- `github.com/modelcontextprotocol/go-sdk`
- `modernc.org/sqlite`

## LLM Providers

NLDA uses an `LLMProvider` abstraction to avoid coupling application logic to a specific provider.

Currently implemented integrations include:

- **Ollama:** Local LLM execution.
- **Anthropic:** Cloud-based LLM integration.

OpenAI integration is a possible future extension.

## Configuration

NLDA supports environment-based configuration.

| Variable | Description | Default |
|---|---|---|
| `NLDA_DB_PATH` | SQLite database file path | `data/northwind.db` |
| `NLDA_LOG_LEVEL` | Logging level | `INFO` |
| `NLDA_QUERY_TIMEOUT` | Query execution timeout | `10s` |
| `NLDA_QUERY_MAX_ROWS` | Maximum rows returned per query | `1000` |
| `NLDA_QUERY_LIMIT` | Default query result limit | `min(15, maxRows)` |
| `NLDA_LLM_PROVIDER` | LLM provider | Empty |
| `NLDA_LLM_API_KEY` | Provider API key, when required | Empty |
| `NLDA_LLM_MODEL` | LLM model | Empty |
| `NLDA_LLM_MAX_TOKENS` | Maximum generated tokens | `1024` |

Example configuration:

```env
NLDA_LLM_PROVIDER=ollama
NLDA_LLM_MODEL=qwen2.5-coder:3b
NLDA_LLM_MAX_TOKENS=1024
NLDA_LLM_API_KEY=
```

For additional configuration details, see [Configuration](docs/configuration.md).

## MCP Tools

NLDA currently exposes seven MCP tools:

| Tool | Description |
|---|---|
| `list_tables` | List database tables. |
| `list_views` | List database views. |
| `get_database_schema` | Retrieve the database schema. |
| `get_table_details` | Retrieve details about a specific table. |
| `get_table_relationships` | Retrieve relationships involving a table. |
| `execute_read_query` | Execute an explicitly provided read-only SQL query. |
| `ask_database` | Generate and execute SQL from a natural language question. |

For tool contracts, parameters, and examples, see [MCP Tools](docs/mcp-tools.md).

## Pagination

The `execute_read_query` and `ask_database` tools support pagination through `limit` and `offset`.

Example:

```json
{
  "statement": "SELECT CustomerID, CompanyName FROM Customers ORDER BY CustomerID",
  "limit": 5,
  "offset": 0
}
```

The response includes:

- `row_count`: Number of rows returned in the current page.
- `columns`: Names of the result columns.
- `rows`: Returned data.
- `has_more`: Whether additional rows are available.
- `limit`: Page size.
- `offset`: Current page offset.

To retrieve the next page:

```text
next_offset = offset + limit
```

Continue while `has_more` is `true`.

Queries should use a deterministic `ORDER BY` clause to ensure consistent pagination.

See [Pagination](docs/pagination.md) for implementation details and limitations.

## Development

Download dependencies:

```bash
go mod download
```

Run all tests:

```bash
go test -count=1 ./...
```

Run static analysis:

```bash
go vet ./...
```

For development setup and execution instructions, see [Development](docs/development.md).

## Documentation

- [Architecture](docs/architecture.md)
- [Configuration](docs/configuration.md)
- [Development](docs/development.md)
- [MCP Tools](docs/mcp-tools.md)
- [Pagination](docs/pagination.md)

## Project Status

NLDA is under active development. Its current focus is providing a reliable MCP interface for read-only database exploration and natural-language querying, while maintaining an extensible application core for future interfaces and integrations.