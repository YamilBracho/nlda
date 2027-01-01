package bootstrap

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"testing"

	"nlda/internal/config"

	//"os"
	"path/filepath"

	"nlda/internal/adapters/outbound/sqlite"
	"nlda/internal/application/nl2sql"

	"time"

	unavailableadapter "nlda/internal/adapters/outbound/llm/unavailable"
	"nlda/internal/application"
	appquery "nlda/internal/application/query"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestContainerClose(t *testing.T) {
	t.Run("nil container", func(t *testing.T) {
		var c *Container

		err := c.Close()

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("nil database", func(t *testing.T) {
		c := &Container{}

		err := c.Close()

		if err != nil {
			t.Fatalf("expected no error, got %v", err)
		}
	})

	t.Run("valid database", func(t *testing.T) {
		db, err := sql.Open("sqlite", ":memory:")
		if err != nil {
			t.Fatalf("open database: %v", err)
		}

		c := &Container{DB: db}

		err = c.Close()
		if err != nil {
			t.Fatalf("close database: %v", err)
		}

		err = db.Ping()
		if err == nil {
			t.Fatalf("expected sql.ErrDBClosed, got %v", err)
		}
	})
}

func TestNewContainerLoadConfigError(t *testing.T) {
	expectedErr := errors.New("configuration error")

	deps := dependencies{
		loadConfig: func() (*config.Config, error) {
			return nil, expectedErr
		},
	}

	container, err := newContainer(context.Background(), deps)

	if container != nil {
		t.Fatal("expected nil container")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected configuration error, got %v", err)
	}
}

func TestNewContainerOpenDatabaseError(t *testing.T) {
	expectedErr := errors.New("database connection error")

	deps := dependencies{
		loadConfig: func() (*config.Config, error) {
			return &config.Config{
				DatabasePath: "test.db",
				LogLevel:     "INFO",
			}, nil
		},
		openDatabase: func(
			ctx context.Context,
			path string,
		) (*sql.DB, error) {
			return nil, expectedErr
		},
	}

	container, err := newContainer(context.Background(), deps)

	if container != nil {
		t.Fatal("expected nil container")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected database error, got %v", err)
	}
}

func createTestDatabase(t *testing.T) *sql.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "test.db")

	// Create and initialize the database file.
	setupDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("create test database: %v", err)
	}

	if err := setupDB.Ping(); err != nil {
		_ = setupDB.Close()
		t.Fatalf("initialize test database: %v", err)
	}

	if err := setupDB.Close(); err != nil {
		t.Fatalf("close setup database: %v", err)
	}

	// Open using NLDA's read-only SQLite adapter.
	db, err := sqlite.Open(context.Background(), dbPath)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}

	return db
}

func TestNewContainerLLMProviderError(t *testing.T) {
	expectedErr := errors.New("LLM initialization error")

	db := createTestDatabase(t)

	deps := dependencies{
		loadConfig: func() (*config.Config, error) {
			return &config.Config{
				DatabasePath: "test.db",
				DatabaseName: "test",
				LogLevel:     "INFO",
				QueryTimeout: 10,
				Limit:        10,
				MaxRows:      100,
			}, nil
		},
		openDatabase: func(
			context.Context,
			string,
		) (*sql.DB, error) {
			return db, nil
		},
		newLLMProvider: func(
			*config.Config,
			*slog.Logger,
		) (nl2sql.LLMProvider, error) {
			return nil, expectedErr
		},
	}

	container, err := newContainer(context.Background(), deps)

	if container != nil {
		t.Fatal("expected nil container")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected LLM error, got %v", err)
	}

	if err := db.Ping(); err == nil {
		t.Fatal("expected database to be closed")
	}
}

func TestNewContainerMCPServerError(t *testing.T) {
	expectedErr := errors.New("MCP server initialization error")

	db := createTestDatabase(t)

	deps := dependencies{
		loadConfig: func() (*config.Config, error) {
			return &config.Config{
				DatabasePath: "test.db",
				DatabaseName: "test",
				LogLevel:     "INFO",
				QueryTimeout: 10 * time.Second,
				Limit:        10,
				MaxRows:      100,
			}, nil
		},

		openDatabase: func(
			context.Context,
			string,
		) (*sql.DB, error) {
			return db, nil
		},

		newLLMProvider: func(
			*config.Config,
			*slog.Logger,
		) (nl2sql.LLMProvider, error) {
			return unavailableadapter.NewProvider(), nil
		},

		newMCPServer: func(
			*application.SchemaService,
			*application.RelationshipService,
			*appquery.QueryService,
			int,
			*nl2sql.NaturalLanguageService,
		) (*sdk.Server, error) {
			return nil, expectedErr
		},
	}

	container, err := newContainer(context.Background(), deps)

	if container != nil {
		t.Fatal("expected nil container")
	}

	if !errors.Is(err, expectedErr) {
		t.Fatalf("expected MCP server error, got %v", err)
	}

	if err := db.Ping(); err == nil {
		t.Fatal("expected database to be closed")
	}
}

func TestNewContainerSuccess(t *testing.T) {
	db := createTestDatabase(t)

	configCalled := false
	llmProviderCalled := false
	mcpServerCalled := false

	cfg := &config.Config{
		DatabasePath: "test.db",
		DatabaseName: "test",
		LogLevel:     "INFO",
		QueryTimeout: 10 * time.Second,
		Limit:        10,
		MaxRows:      100,
		Warnings:     []string{},
	}

	deps := dependencies{
		loadConfig: func() (*config.Config, error) {
			configCalled = true
			return cfg, nil
		},

		openDatabase: func(
			ctx context.Context,
			path string,
		) (*sql.DB, error) {
			return db, nil
		},

		newLLMProvider: func(
			cfg *config.Config,
			logger *slog.Logger,
		) (nl2sql.LLMProvider, error) {
			llmProviderCalled = true
			return unavailableadapter.NewProvider(), nil
		},

		newMCPServer: func(
			schemaService *application.SchemaService,
			relationshipService *application.RelationshipService,
			queryService *appquery.QueryService,
			limit int,
			naturalLanguageService *nl2sql.NaturalLanguageService,
		) (*sdk.Server, error) {
			mcpServerCalled = true

			if schemaService == nil {
				t.Error("expected schema service")
			}

			if relationshipService == nil {
				t.Error("expected relationship service")
			}

			if queryService == nil {
				t.Error("expected query service")
			}

			if naturalLanguageService == nil {
				t.Error("expected natural language service")
			}

			if limit != cfg.Limit {
				t.Errorf("expected limit %d, got %d", cfg.Limit, limit)
			}

			return &sdk.Server{}, nil
		},
	}

	container, err := newContainer(context.Background(), deps)

	if err != nil {
		t.Fatalf("expected successful container creation, got %v", err)
	}

	if container == nil {
		t.Fatal("expected non-nil container")
	}

	// Verify all dependencies were initialized.
	if !configCalled {
		t.Error("expected configuration to be loaded")
	}

	if !llmProviderCalled {
		t.Error("expected LLM provider to be initialized")
	}

	if !mcpServerCalled {
		t.Error("expected MCP server to be initialized")
	}

	// Verify container components.
	if container.Config != cfg {
		t.Error("unexpected configuration")
	}

	if container.Logger == nil {
		t.Error("expected logger")
	}

	if container.DB == nil {
		t.Error("expected database connection")
	}

	if container.Server == nil {
		t.Error("expected MCP server")
	}

	if container.SchemaService == nil {
		t.Error("expected schema service")
	}

	if container.RelationshipService == nil {
		t.Error("expected relationship service")
	}

	if container.QueryService == nil {
		t.Error("expected query service")
	}

	if container.NaturalLanguageService == nil {
		t.Error("expected natural language service")
	}

	// Close the container.
	if err := container.Close(); err != nil {
		t.Fatalf("close container: %v", err)
	}

	// Verify database was closed.
	if err := db.Ping(); err == nil {
		t.Error("expected database to be closed")
	}
}


func TestNew(t *testing.T) {
    // Create a temporary SQLite database.
    dbPath := filepath.Join(t.TempDir(), "northwind.db")

    setupDB, err := sql.Open("sqlite", dbPath)
    if err != nil {
        t.Fatalf("open setup database: %v", err)
    }

    if err := setupDB.Ping(); err != nil {
        t.Fatalf("initialize setup database: %v", err)
    }

    if err := setupDB.Close(); err != nil {
        t.Fatalf("close setup database: %v", err)
    }

    // Configure environment variables.
    t.Setenv("NLDA_DB_PATH", dbPath)
    t.Setenv("NLDA_LOG_LEVEL", "DEBUG")
    t.Setenv("NLDA_QUERY_TIMEOUT", "10s")
    t.Setenv("NLDA_QUERY_MAX_ROWS", "1000")
    t.Setenv("NLDA_QUERY_LIMIT", "15")
    t.Setenv("NLDA_LLM_PROVIDER", "ollama")
    t.Setenv("NLDA_LLM_MODEL", "qwen2.5-coder:3b")
    t.Setenv("NLDA_LLM_MAX_TOKENS", "1024")

    // Execute the real container constructor.
    container, err := New(context.Background())
    if err != nil {
        t.Fatalf("New() returned unexpected error: %v", err)
    }

    if container == nil {
        t.Fatal("expected container, got nil")
    }

    // Verify dependencies.
    if container.Config == nil {
        t.Error("expected Config, got nil")
    }

    if container.Logger == nil {
        t.Error("expected Logger, got nil")
    }

    if container.DB == nil {
        t.Error("expected DB, got nil")
    }

    if container.Server == nil {
        t.Error("expected MCP Server, got nil")
    }

    if container.SchemaService == nil {
        t.Error("expected SchemaService, got nil")
    }

    if container.RelationshipService == nil {
        t.Error("expected RelationshipService, got nil")
    }

    if container.QueryService == nil {
        t.Error("expected QueryService, got nil")
    }

    if container.NaturalLanguageService == nil {
        t.Error("expected NaturalLanguageService, got nil")
    }

    // Release resources.
    if err := container.Close(); err != nil {
        t.Errorf("close container: %v", err)
    }
}
