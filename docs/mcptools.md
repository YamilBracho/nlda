# NLDA MCP Tools

## 1. Overview

NLDA (Northwind Language Database Assistant) exposes seven tools through its Model Context Protocol (MCP) server.

These tools allow MCP clients to:

- Discover database tables and views.
- Inspect database objects and their columns.
- Explore foreign key relationships.
- Retrieve the complete database schema.
- Execute existing read-only SQL queries.
- Ask natural-language questions about database information.

### Server information

| Property | Value |
|---|---|
| Name | `nlda` |
| Version | `1.0.0` |
| Protocol | Model Context Protocol (MCP) |
| Database | Northwind (SQLite) |

## 2. Available tools

| Tool | Description | Input |
|---|---|---|
| `list_tables` | Lists database tables. | None |
| `list_views` | Lists database views. | None |
| `get_table_details` | Retrieves the structure of a table. | `table_name` |
| `get_database_schema` | Retrieves the complete database schema. | None |
| `get_table_relationships` | Retrieves incoming and outgoing relationships. | `table_name` |
| `execute_read_query` | Executes an existing SQL SELECT or WITH query. | `statement`, `limit`, `offset` |
| `ask_database` | Answers natural-language database questions. | `question`, `limit`, `offset` |

## 3. Tool selection guidelines

### Natural-language questions

Use `ask_database` as the primary tool whenever the user asks questions in natural language about database information.

Examples:

- How many customers are in the database?
- Which products have the highest unit prices?
- Show the total orders for each customer.
- What was the sales performance