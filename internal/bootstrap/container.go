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
	"nlda/internal/adapters/outbound/sqlite"
	"nlda/internal/application"
	"nlda/internal/config"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	inboundmcp "nlda/internal/adapters/inbound/mcp"
	appquery "nlda/internal/application/query"
)

// DI Container
type Container struct {
	Config              *config.Config
	Logger              *slog.Logger
	DB                  *sql.DB
	Server              *sdk.Server
	SchemaService       *application.SchemaService
	RelationshipService *application.RelationshipService
	QueryService        *appquery.QueryService
}

// -----------------------------------------------------------------
// Creates a new Container
// -----------------------------------------------------------------
func New(ctx context.Context) (*Container, error) {

	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("load configuration: %w", err)
	}

	// Creates Logger
	logger := NewLogger(cfg.LogLevel)

	// Database connection
	db, err := sqlite.Open(ctx, cfg.DatabasePath)
	if err != nil {
		return nil, fmt.Errorf("initialize database: %w", err)
	}

	// If error, close database connection
	defer func() {
		if err != nil {
			db.Close()
		}
	}()

	logger.Info("SQLite connection established")

	// Create SchemaRepository, SchemaService and RelationShipService
	schemaRepository := sqlite.NewSchemaRepository(db)
	schemaService := application.NewSchemaService(schemaRepository)
	relationshipService := application.NewRelationshipService(schemaService)

	// Creates QueryRepository and QueryService
	queryRepository := sqlite.NewQueryRepository(
		db,
		cfg.QueryTimeout,
		cfg.MaxRows,
	)
	queryService := appquery.NewQueryService(queryRepository, cfg.Limit, cfg.MaxRows)

	// Create MCP Server
	server, err := inboundmcp.NewServer(
		schemaService,
		relationshipService,
		queryService,
		cfg.Limit,
	)
	if err != nil {
		return nil, fmt.Errorf("initialize MCP server: %w", err)
	}

	return &Container{
		Config:              cfg,
		Logger:              logger,
		DB:                  db,
		Server:              server,
		SchemaService:       schemaService,
		RelationshipService: relationshipService,
		QueryService:        queryService,
	}, nil

}

// -----------------------------------------------------------------
// Closes Container
// basically the only resource suitable to be closed is the
// database connection
// -----------------------------------------------------------------
func (c *Container) Close() error {

	if c.DB != nil {
		return c.DB.Close()
	}

	return nil
}
