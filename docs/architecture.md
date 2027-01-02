# NLDA Architecture

## 1. Overview

NLDA (Northwind Language Database Assistant) is a Go application designed to provide AI assistants with natural-language access to a relational database.

The project follows Clean Architecture principles and uses a layered design to separate business logic, application services, infrastructure, and external interfaces.

The primary interface is an MCP (Model Context Protocol) server. The architecture also allows the application core to be reused by future interfaces, such as an independent HTTP API or web application.

## 2. Architectural Principles

NLDA follows these principles:

- **Separation of concerns:** Each layer has a clearly defined responsibility.
- **Dependency inversion:** Application services depend on interfaces rather than infrastructure implementations.
- **Provider independence:** LLM integrations are isolated behind an `LLMProvider` abstraction.
- **Infrastructure isolation:** SQLite and MCP SDK details remain outside the application core.
- **Testability:** Application components can be tested using mocks and controlled dependencies.
- **Read-only database access:** Database queries are validated and restricted to read operations.

## 3. High-Level Architecture

```mermaid
flowchart TB
    Client["MCP Client"]
    MCP["MCP Server<br/>Inbound Adapter"]
    App["Application Layer"]
    Domain["Domain Layer"]
    SQLite["SQLite Adapter"]
    LLM["LLM Provider Adapter"]

    Client --> MCP
    MCP --> App
    App --> Domain
    App --> SQLite
    App --> LLM
```

The MCP server receives tool requests and delegates them to application services.

Application services coordinate database operations and natural-language processing. They do not depend directly on the MCP SDK or a specific LLM provider.

## 4. Project Structure

The main source-code organization is:

```text
NLDA/
├── cmd/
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
│   └── domain/
│       └── query/
├── tests/
│   └── integration/
├── docs/
├── go.mod
└── README.md
```

## 5. Architectural Layers

### 5.1 Inbound Adapters

Location:

`internal/adapters/inbound/`

Inbound adapters expose application functionality to external clients.

The MCP adapter implements the Model Context Protocol and provides tools for:

- Listing database tables.
- Listing database views.
- Inspecting table details.
- Executing read-only SQL queries.
- Asking questions about the database using natural language.

The adapter translates MCP requests into calls to application services and converts their results into MCP responses.

### 5.2 Application Layer

Location:

`internal/application/`

The application layer contains the use cases and coordinates the execution of application operations.

Important components include:

**SchemaService**

Provides database schema discovery and inspection.

**RelationshipService**

Provides information about relationships between database objects.

**QueryService**

Coordinates read-only SQL execution, including query limits and pagination.

**NaturalLanguageService**

Coordinates the NL2SQL workflow:

1. Validates the user's question and pagination parameters.
2. Retrieves database schema context.
3. Builds the SQL generation prompt.
4. Calls the configured LLM provider.
5. Executes the generated SQL through the read-query interface.
6. Returns the generated SQL, explanation, and query results.

### 5.3 Domain Layer

Location:

`internal/domain/`

The domain layer contains application-independent models and contracts.

It represents concepts such as database objects, relationships, and query results.

Domain models should not depend on MCP SDK types, SQLite implementation details, or vendor-specific LLM structures.

### 5.4 Outbound Adapters

Location:

`internal/adapters/outbound/`

Outbound adapters implement the interfaces required by the application layer.

**SQLite Adapter**

Uses `modernc.org/sqlite` to access the Northwind database.

Responsibilities include:

- Database connection management.
- Schema retrieval.
- Relationship retrieval.
- Read-only query execution.
- SQL validation.
- Query timeouts and pagination.

**LLM Adapters**

Implement the common `LLMProvider` interface.

Current integrations include:

- Ollama.
- Anthropic.

An unavailable provider implementation is also available for configurations where a usable provider cannot be initialized.

The OpenAI adapter directory exists, but its integration is not yet implemented.

### 5.5 Bootstrap

Location:

`internal/bootstrap/`

The bootstrap package is responsible for constructing the application's dependencies.

It initializes configuration, logging, database access, application services, LLM providers, and the MCP server.

The application initialization is centralized through the container, avoiding dependency construction inside individual handlers.

## 6. NL2SQL Workflow

The natural-language query process follows this sequence:

```mermaid
sequenceDiagram
    participant Client as MCP Client
    participant Handler as AskDatabaseHandler
    participant Service as NaturalLanguageService
    participant Schema as SchemaContextService
    participant LLM as LLMProvider
    participant Query as QueryService
    participant DB as SQLite

    Client->>Handler: ask_database(question, limit, offset)
    Handler->>Service: Ask(...)
    Service->>Schema: Get schema context
    Schema-->>Service: Database schema
    Service->>LLM: GenerateSQL(prompt)
    LLM-->>Service: SQL and explanation
    Service->>Query: ExecuteReadQuery(...)
    Query->>DB: Execute validated SQL
    DB-->>Query: Query results
    Query-->>Service: Paginated results
    Service-->>Handler: NaturalLanguageResult
    Handler-->>Client: MCP response
```

The LLM generates SQL, but database execution is delegated to the application's read-query execution interface.

Generated SQL must pass the read-only validation implemented by the SQLite adapter before execution.

## 7. Dependency Direction

The intended dependency direction is:

- Inbound adapters depend on application interfaces and services.
- Application services depend on domain models and abstractions.
- Outbound adapters implement application-defined interfaces.
- Bootstrap assembles concrete implementations.

The application layer must not import concrete MCP, SQLite, or LLM vendor implementations.

This allows the same application services to be reused by additional inbound adapters.

## 8. Testing Strategy

NLDA uses different levels of testing:

**Unit tests**

Validate individual services, handlers, configuration, SQL validation, and LLM adapters using controlled dependencies and mocks.

**Integration tests**

Validate interactions between application services, the SQLite database, and other real infrastructure components.

**Pagination tests**

Verify page limits, offsets, `HasMore`, final-page behavior, and consecutive pages.

The complete test suite can be executed with:

```bash
go test -count=1 ./...
```

## 9. Future Extensions

The architecture is designed to support future capabilities:

- Independent HTTP API.
- Web application.
- Additional LLM providers.
- Additional database adapters.
- Database-driven business metric definitions.
- Expanded business glossary and semantic validation.

These extensions should reuse the existing application core rather than duplicate business logic in new interfaces.

---

**Architecture status:** The MCP interface, application services, SQLite integration, and current NL2SQL workflow are implemented. The independent HTTP interface remains a future extension.