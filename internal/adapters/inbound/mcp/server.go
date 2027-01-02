// ----------------------------------------------------------------
// Server
// Definition for MCP Server
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import (
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ----------------------------------------------------------------
// Constructor
// NewServer creates and configures the NLDA MCP server.
// ----------------------------------------------------------------
func NewServer(
	schemaService schemaProvider,
	relationShipService tableRelationshipReader,
	queryService readQueryExecutor,
	defaultLimit int,
	naturalLanguageService naturalLanguageQueryService,
) (*sdk.Server, error) {

	server := sdk.NewServer(
		&sdk.Implementation{
			Name:    "nlda",
			Version: "1.0.0",
		},
		nil,
	)

	// Registers list_tables tool.
	listTablesHandler := NewListTablesHandler(schemaService)
	if err := registerTool(
		server,
		&sdk.Tool{
			Name:        "list_tables",
			Description: "Returns the names of all tables in the Northwind database.",
		},
		listTablesHandler.Handle,
	); err != nil {
		return nil, err
	}

	// Registers list_views tool.
	listViewsHandler := NewListViewsHandler(schemaService)
	if err := registerTool(
		server,
		&sdk.Tool{
			Name:        "list_views",
			Description: "Returns the names of all views in the Northwind database.",
		},
		listViewsHandler.Handle,
	); err != nil {
		return nil, err
	}

	// Registers get_table_details tool.
	getTableDetailsHandler := NewGetTableDetailsHandler(schemaService)
	if err := registerTool(
		server,
		&sdk.Tool{
			Name:        "get_table_details",
			Description: "Returns the columns and foreign key relationships of a database table.",
		},
		getTableDetailsHandler.Handle,
	); err != nil {
		return nil, err
	}

	// Registers get_database_schema tool.
	getDatabaseSchemaHandler := NewGetDatabaseSchemaHandler(schemaService)
	if err := registerTool(
		server,
		&sdk.Tool{
			Name:        "get_database_schema",
			Description: "Returns the Northwind database schema, including tables, views, columns, and foreign key relationships. Use this tool when the user explicitly requests schema information or when additional schema details are needed for a database development task. For ordinary natural-language data questions, prefer ask_database, which retrieves the schema internally.",
		},
		getDatabaseSchemaHandler.Handle,
	); err != nil {
		return nil, err
	}

	// Registers get_table_relationships tool.
	getTableRelationshipsHandler := NewGetTableRelationshipsHandler(
		relationShipService,
	)
	if err := registerTool(
		server,
		&sdk.Tool{
			Name:        "get_table_relationships",
			Description: "Returns incoming and outgoing foreign key relationships for a database table.",
		},
		getTableRelationshipsHandler.Handle,
	); err != nil {
		return nil, err
	}

	// Registers execute_read_query tool.
	executeReadQueryHandler := NewExecuteReadQueryHandler(queryService, defaultLimit)
	if err := registerTool(
		server,
		&sdk.Tool{
			Name:        "execute_read_query",
			Description: "Executes an existing SQL SELECT or WITH query against the Northwind database. Use this tool only when the user explicitly provides SQL or specifically requests execution of an already prepared SQL statement. Do not use this tool to independently answer natural-language database questions; use ask_database instead.",
		},
		executeReadQueryHandler.Handle,
	); err != nil {
		return nil, err
	}

	// Registers ask_database tool
	askDatabaseHandler := NewAskDatabaseHandler(
		naturalLanguageService,
		defaultLimit,
	)
	if err := registerTool(
		server,
		&sdk.Tool{
			Name:        "ask_database",
			Description: "PRIMARY TOOL for answering natural-language questions about the Northwind database. Use this tool whenever the user asks a question in natural language about database information, business metrics, aggregations, filtering, grouping, or reporting. NLDA handles semantic validation, SQL generation through its configured LLM provider, read-only SQL validation, and query execution. Do not generate SQL yourself for these requests. Do not use execute_read_query as a substitute for this tool.",
		},
		askDatabaseHandler.Handle,
	); err != nil {
		return nil, err
	}

	return server, nil
}
