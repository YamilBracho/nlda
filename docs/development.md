# NLDA Development Guide

## 1. Overview

This document describes how to prepare the development environment, configure NLDA, run the MCP server, and execute the automated tests.

NLDA (Northwind Language Database Assistant) is a Go application that exposes database inspection and natural-language database querying capabilities through the Model Context Protocol (MCP).

## 2. Requirements

The development environment requires:

| Component | Requirement |
|---|---|
| Operating system | Windows, Linux, or macOS |
| Go | 1.27.5 or later |
| Database | SQLite |
| Database driver | `modernc.org/sqlite` |
| MCP SDK | `github.com/modelcontextprotocol/go-sdk` |
| LLM provider | Ollama or Anthropic |
| Git | Recommended for source control |

An LLM provider is required for natural-language queries through `ask_database`.

The other database inspection and SQL execution tools do not require an LLM provider.

## 3. Project structure

The project follows Clean Architecture principles.

```text
NLDA/
├── cmd/
│   └── main.go
├── data/
│   └── northwind.db
├── docs/
│   ├── architecture.md
│   ├── configuration.md
│   ├── development.md
│   ├── mcp-tools.md
│   └── pagination.md
├── internal/
│   ├── adapters/
│   │   ├── inbound/
│   │   │   └── mcp/
│   │   └── outbound/
│   │       ├── llm/
│   │       │   ├── anthropic/
│   │       │   ├── ollama/
│   │       │   ├── openai/
│   │       │   └── unavailable/
│   │       └── sqlite/
│   ├── application/
│   │   ├── nl2sql/
│   │   └── query/
│   ├── bootstrap/
│   │   └── llm/
│   ├── config/
│   ├── domain/
│   └── utils/
├── tests/
│   └── integration/
├── .env
├── .env.example
├── go.mod
└── README.md
```

The directory structure is illustrative. Individual packages may contain additional source and test files.

## 4. Getting the source code

Clone the repository:

```powershell
git clone <repository-url>
```

Navigate to the project directory:

```powershell
cd NLDA
```

Download the Go dependencies:

```powershell
go mod download
```

Verify the Go installation:

```powershell
go version
```

Check the project dependencies:

```powershell
go mod verify
```

## 5. Database configuration

NLDA uses a SQLite Northwind database.

The default database path is:

```text
data/northwind.db
```

The database must exist before starting NLDA.

The SQLite adapter opens the database in read-only mode, preventing the application from modifying the database through its database connection.

Verify that the database file exists:

```powershell
Test-Path .\data\northwind.db
```

The command should return:

```text
True
```

If the database is stored elsewhere, configure its absolute path through `NLDA_DB_PATH`.

## 6. Environment configuration

NLDA supports environment variables and a `.env` file.

Create a `.env` file in the project root.

Example configuration using Ollama:

```env
NLDA_LOG_LEVEL=INFO

NLDA_DB_PATH=data/northwind.db

NLDA_QUERY_TIMEOUT=10s
NLDA_QUERY_MAX_ROWS=1000
NLDA_QUERY_LIMIT=15

NLDA_LLM_PROVIDER=ollama
NLDA_LLM_API_KEY=
NLDA_LLM_MODEL=qwen2.5-coder:3b
NLDA_LLM_MAX_TOKENS=1024
```

The values shown are the project's default configuration values, except for the selected Ollama provider and model.

Refer to `configuration.md` for the complete configuration reference.

## 7. Configuring Ollama

Ollama allows NLDA to use a locally hosted LLM.

### 7.1 Install Ollama

Download and install Ollama from:

https://ollama.com/

Verify the installation:

```powershell
ollama --version
```

### 7.2 Download a model

For the example configuration, download:

```powershell
ollama pull qwen2.5-coder:3b
```

Verify that the model is available:

```powershell
ollama list
```

### 7.3 Verify Ollama

Ensure the Ollama service is running.

Test the model:

```powershell
ollama run qwen2.5-coder:3b
```

Enter a simple prompt to verify that the model responds.

Exit the interactive session when finished.

### 7.4 Configure NLDA

Set the following variables in `.env`:

```env
NLDA_LLM_PROVIDER=ollama
NLDA_LLM_MODEL=qwen2.5-coder:3b
NLDA_LLM_API_KEY=
NLDA_LLM_MAX_TOKENS=1024
```

NLDA uses the configured provider through its LLM abstraction.

The application bootstrap is responsible for selecting the appropriate provider implementation.

## 8. Configuring Anthropic

NLDA also provides an Anthropic adapter.

To use Anthropic, configure:

```env
NLDA_LLM_PROVIDER=anthropic
NLDA_LLM_API_KEY=<your-anthropic-api-key>
NLDA_LLM_MODEL=<supported-anthropic-model>
NLDA_LLM_MAX_TOKENS=1024
```

Use a valid API key and a model supported by the Anthropic API.

Keep API keys outside source control. Do not commit `.env` files containing credentials.

If the Anthropic provider is selected without an API key, NLDA uses its unavailable provider implementation and records a warning.

## 9. Running the MCP server

NLDA exposes its MCP server through standard input/output (STDIO).

From the project root, run:

```powershell
go run ./cmd
```

The server communicates with MCP clients through standard input and standard output.

Diagnostic logs are written to standard error (`stderr`) to avoid interfering with the MCP protocol messages transmitted through standard output (`stdout`).

For production or external MCP client configuration, use the executable generated by the build process.

## 10. Building the application

Build the Windows executable:

```powershell
go build -o nlda.exe ./cmd
```

Run the executable:

```powershell
.\nlda.exe
```

The executable starts the MCP server using STDIO transport.

The MCP client is responsible for launching the process and maintaining the input/output communication channels.

## 11. Connecting an MCP client

Configure your MCP client to launch the NLDA executable using STDIO transport.

The configuration generally requires:

- The executable path.
- The executable arguments, if any.
- The environment variables required by NLDA.

For example, the process configuration conceptually contains:

```text
Command: C:\path\to\NLDA\nlda.exe
Arguments: none
Transport: STDIO
```

The exact configuration format depends on the MCP client.

After connecting, verify that the client discovers the seven NLDA tools:

- `list_tables`
- `list_views`
- `get_table_details`
- `get_database_schema`
- `get_table_relationships`
- `execute_read_query`
- `ask_database`

Refer to `mcp-tools.md` for tool descriptions, parameters, and response structures.

## 12. Running tests

Run all tests:

```powershell
go test -count=1 ./...
```

The `-count=1` option disables test result caching.

Run tests for an individual package:

```powershell
go test -v -count=1 ./internal/application
```

Run the MCP adapter tests:

```powershell
go test -v -count=1 ./internal/adapters/inbound/mcp
```

Run the NL2SQL tests:

```powershell
go test -v -count=1 ./internal/application/nl2sql
```

Run integration tests:

```powershell
go test -v -count=1 ./tests/integration
```

Run tests with coverage:

```powershell
go test -cover -count=1 ./...
```

## 13. Development workflow

A recommended development workflow is:

1. Create a feature branch.
2. Implement changes in the appropriate architectural layer.
3. Add or update unit tests.
4. Run tests for the modified package.
5. Run the complete test suite.
6. Review the changes.
7. Update the relevant documentation.
8. Commit the changes.

Before committing:

```powershell
gofmt -w .
go test -count=1 ./...
go vet ./...
```

Review the output of each command before committing.

## 14. Troubleshooting

### LLM provider is not configured

Example error:

```text
ask_database: generate SQL: LLM provider is not configured
```

Possible causes:

- `NLDA_LLM_PROVIDER` is empty.
- The selected provider is not implemented.
- Provider configuration is invalid.

Verify the `.env` file and the provider selection.

For local execution, configure Ollama:

```env
NLDA_LLM_PROVIDER=ollama
NLDA_LLM_MODEL=qwen2.5-coder:3b
```

### Ollama model is unavailable

Verify that the model is installed:

```powershell
ollama list
```

Download it if necessary:

```powershell
ollama pull qwen2.5-coder:3b
```

Ensure the Ollama service is running.

### Database file not found

Verify:

```powershell
Test-Path .\data\northwind.db
```

Check `NLDA_DB_PATH` if the database is stored in another location.

### MCP client cannot connect

Verify:

- The executable path is correct.
- The executable can be launched independently.
- The MCP client uses STDIO transport.
- Diagnostic logs are written to stderr rather than stdout.
- The process is not being terminated immediately after startup.

### Tests fail

Run the affected package tests with verbose output:

```powershell
go test -v -count=1 ./path/to/package
```

Inspect the first failure before investigating subsequent failures.

## 15. Current implementation status

The current NLDA implementation includes:

- MCP server using STDIO transport.
- SQLite database integration.
- Database schema discovery.
- Table and view inspection.
- Foreign key relationship discovery.
- Read-only SQL execution.
- Natural-language-to-SQL processing.
- LLM provider abstraction.
- Ollama and Anthropic adapters.
- Query pagination.
- Unit and integration tests.

The OpenAI adapter directory exists, but a functional OpenAI provider implementation is not yet available.

An independent HTTP API and web application remain potential future extensions.

---

## 16. Additional documentation

For more information, consult:

| Document | Description |
|---|---|
| `architecture.md` | Architectural design and component responsibilities. |
| `configuration.md` | Environment variables