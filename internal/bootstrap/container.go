// -----------------------------------------------------------------
// container
// Creates a object container used for DI
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package bootstrap

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	inboundmcp "nlda/internal/adapters/inbound/mcp"
	"nlda/internal/adapters/outbound/sqlite"
	"nlda/internal/application"
	"nlda/internal/application/nl2sql"
	appquery "nlda/internal/application/query"
	"nlda/internal/config"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	llmfactory "nlda/internal/bootstrap/llm"
)

// Container holds the application's dependencies.
type Container struct {
	Config                 *config.Config
	Logger                 *slog.Logger
	DB                     *sql.DB
	Server                 *sdk.Server
	SchemaService          *application.SchemaService
	RelationshipService    *application.RelationshipService
	QueryService           *appquery.QueryService
	NaturalLanguageService *nl2sql.NaturalLanguageService
}

// dependencies allows external dependencies to be replaced in tests.
type dependencies struct {
	loadConfig func() (*config.Config, error)

	openDatabase func(
		context.Context,
		string,
	) (*sql.DB, error)

	newLLMProvider func(
		*config.Config,
		*slog.Logger,
	) (nl2sql.LLMProvider, error)

	newMCPServer func(
		*application.SchemaService,
		*application.RelationshipService,
		*appquery.QueryService,
		int,
		*nl2sql.NaturalLanguageService,
	) (*sdk.Server, error)
}

// ----------------------------------------------------------------
// New creates a new application container.
// ----------------------------------------------------------------
func New(ctx context.Context) (*Container, error) {

	deps := dependencies{
		loadConfig:     config.Load,
		openDatabase:   sqlite.Open,
		newLLMProvider: llmfactory.NewLLMProvider,

		newMCPServer: func(
			schemaService *application.SchemaService,
			relationshipService *application.RelationshipService,
			queryService *appquery.QueryService,
			limit int,
			naturalLanguageService *nl2sql.NaturalLanguageService,
		) (*sdk.Server, error) {
			return inboundmcp.NewServer(
				schemaService,
				relationshipService,
				queryService,
				limit,
				naturalLanguageService,
			)
		},
	}

	return newContainer(ctx, deps)
}

// ----------------------------------------------------------------
// newContainer builds the application using the provided 
// dependencies.
// ----------------------------------------------------------------
func newContainer(
	ctx context.Context,
	deps dependencies,
) (*Container, error) {

	cfg, err := deps.loadConfig()
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}

	logger := NewLogger(cfg.LogLevel)

	// Register configuration warnings.
	for _, warning := range cfg.Warnings {
		logger.Warn(warning)
	}

	// Database connection.
	db, err := deps.openDatabase(ctx, cfg.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	// Close database if initialization fails.
	success := false
	defer func() {
		if !success {
			_ = db.Close()
		}
	}()

	logger.Info("SQLite connection established")

	// Schema services.
	schemaRepository := sqlite.NewSchemaRepository(
		db,
		cfg.DatabaseName,
	)

	schemaService := application.NewSchemaService(schemaRepository)

	relationshipService := application.NewRelationshipService(
		schemaService,
	)

	// Query services.
	queryRepository := sqlite.NewQueryRepository(
		db,
		cfg.QueryTimeout,
		cfg.MaxRows,
	)

	queryService := appquery.NewQueryService(
		queryRepository,
		cfg.Limit,
		cfg.MaxRows,
	)

	// LLM provider.
	llmProvider, err := deps.newLLMProvider(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("initialize LLM provider: %w", err)
	}

	// Natural Language to SQL.
	schemaContextService := nl2sql.NewSchemaContextService(
		schemaService,
	)

	businessGlossary := nl2sql.NewNorthwindBusinessGlossary()

	promptBuilder := nl2sql.NewSQLPromptBuilder(
		"SQLite",
		businessGlossary,
	)

	businessMetricCatalog := nl2sql.NewDefaultBusinessMetricCatalog()
	businessMetricValidator := nl2sql.NewBusinessMetricValidator(
		businessMetricCatalog,
	)

	naturalLanguageService := nl2sql.NewNaturalLanguageService(
		llmProvider,
		schemaContextService,
		promptBuilder,
		queryService,
		businessMetricValidator,
	)

	// MCP Server.
	server, err := deps.newMCPServer(
		schemaService,
		relationshipService,
		queryService,
		cfg.Limit,
		naturalLanguageService,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize MCP server: %w", err)
	}

	success = true

	return &Container{
		Config:                 cfg,
		Logger:                 logger,
		DB:                     db,
		Server:                 server,
		SchemaService:          schemaService,
		RelationshipService:    relationshipService,
		QueryService:           queryService,
		NaturalLanguageService: naturalLanguageService,
	}, nil
}

// ----------------------------------------------------------------
// Close releases the container's resources.
// ----------------------------------------------------------------
func (c *Container) Close() error {
	if c != nil && c.DB != nil {
		return c.DB.Close()
	}

	return nil
}
