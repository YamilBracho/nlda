package integration

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"

	sqliteadapter "nlda/internal/adapters/outbound/sqlite"
	"nlda/internal/utils"

	_ "modernc.org/sqlite"
)

func TestSchemaRepository(t *testing.T) {
	ctx := context.Background()

	dbPath := filepath.Join(
		t.TempDir(),
		"northwind_test.db",
	)

	t.Log("Creating temporary database:", dbPath)

	// Prepare database using a writable connection.
	setupDB, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatal(err)
	}
	defer setupDB.Close()

	// Enable foreign key enforcement for this connection.
	_, err = setupDB.ExecContext(
		ctx,
		"PRAGMA foreign_keys = ON",
	)
	if err != nil {
		t.Fatal(err)
	}

	// Create parent table.
	_, err = setupDB.ExecContext(ctx, `
        CREATE TABLE customers (
            customer_id INTEGER PRIMARY KEY,
            company_name TEXT NOT NULL
        )
    `)
	if err != nil {
		t.Fatal(err)
	}

	// Create related table.
	_, err = setupDB.ExecContext(ctx, `
        CREATE TABLE orders (
            order_id INTEGER PRIMARY KEY,
            customer_id INTEGER NOT NULL,
            order_date TEXT,
            FOREIGN KEY (customer_id)
                REFERENCES customers(customer_id)
        )
    `)
	if err != nil {
		t.Fatal(err)
	}

	// Create a view.
	_, err = setupDB.ExecContext(ctx, `
        CREATE VIEW customer_orders AS
        SELECT
            c.customer_id,
            c.company_name,
            o.order_id,
            o.order_date
        FROM customers c
        JOIN orders o
            ON c.customer_id = o.customer_id
    `)
	if err != nil {
		t.Fatal(err)
	}

	if err := setupDB.Close(); err != nil {
		t.Fatal(err)
	}

	t.Log("Database objects created")

	// Open database in read-only mode.
	db, err := sqliteadapter.Open(ctx, dbPath)
	if err != nil {
		t.Fatalf("open read-only database: %v", err)
	}
	defer db.Close()

	t.Log("Database opened in read-only mode")

	databaseName, err := utils.GetDbNameFromPath(dbPath)
	if err != nil {
		t.Fatalf("%v", err)
	}

	// Initialize repository.
	repository := sqliteadapter.NewSchemaRepository(db, databaseName)

	// Retrieve database schema.
	schema, err := repository.GetSchema(ctx)
	if err != nil {
		t.Fatalf("get database schema: %v", err)
	}

	t.Log("Discovered objects:", len(schema.Objects))

	// Validate discovered objects.
	if len(schema.Objects) != 3 {
		t.Fatalf(
			"expected 3 objects, got %d",
			len(schema.Objects),
		)
	}

	var customersFound bool
	var ordersFound bool
	var viewFound bool

	for _, object := range schema.Objects {
		t.Logf(
			"Object: %s | Type: %s | Columns: %d | Foreign Keys: %d",
			object.Name,
			object.Type,
			len(object.Columns),
			len(object.ForeignKeys),
		)

		switch object.Name {
		case "customers":
			customersFound = true

			if len(object.Columns) != 2 {
				t.Errorf(
					"expected 2 customer columns, got %d",
					len(object.Columns),
				)
			}

			if !object.Columns[0].IsPrimaryKey {
				t.Error("customer_id should be a primary key")
			}

		case "orders":
			ordersFound = true

			if len(object.ForeignKeys) != 1 {
				t.Errorf(
					"expected 1 foreign key, got %d",
					len(object.ForeignKeys),
				)
			} else {
				fk := object.ForeignKeys[0]

				if fk.ReferencedTable != "customers" {
					t.Errorf(
						"expected reference to customers, got %s",
						fk.ReferencedTable,
					)
				}
			}

		case "customer_orders":
			viewFound = true

			if object.Type != "view" {
				t.Errorf(
					"expected view, got %s",
					object.Type,
				)
			}
		}
	}

	if !customersFound {
		t.Error("customers table not found")
	}

	if !ordersFound {
		t.Error("orders table not found")
	}

	if !viewFound {
		t.Error("customer_orders view not found")
	}

	t.Log("Schema repository test completed successfully")
}
