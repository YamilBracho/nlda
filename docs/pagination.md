# NLDA Query Pagination

## 1. Overview

NLDA supports offset-based pagination for database queries.

Pagination is available through both MCP tools:

- `execute_read_query`
- `ask_database`

Both tools use the same pagination parameters and return the same pagination metadata through the `QueryResults` structure.

The purpose of pagination is to retrieve large query results in smaller, manageable pages.

## 2. Pagination parameters

Both tools support the following parameters:

| Parameter | Type | Description |
|---|---|---|
| `limit` | integer | Maximum number of rows requested for the current page. |
| `offset` | integer | Number of rows to skip before returning results. |

### Limit

The `limit` parameter controls the maximum number of rows requested.

Behavior:

- A value of zero uses the configured default limit.
- Negative values are rejected.
- The application service enforces the configured maximum row limit.

### Offset

The `offset` parameter specifies how many rows should be skipped.

Behavior:

- A value of zero starts from the first row.
- Positive values skip the specified number of rows.
- Negative values are rejected.

## 3. Pagination example

Consider a query that returns 15 records.

Using a page size of five:

| Page | Limit | Offset |
|---|---:|---:|
| 1 | 5 | 0 |
| 2 | 5 | 5 |
| 3 | 5 | 10 |

The SQL query should use a deterministic `ORDER BY` clause to ensure consistent ordering.

Example:

```sql
SELECT CustomerID, CompanyName
FROM Customers
ORDER BY CustomerID;
```

### First page

```json
{
  "statement": "SELECT CustomerID, CompanyName FROM Customers ORDER BY CustomerID",
  "limit": 5,
  "offset": 0
}
```

### Second page

```json
{
  "statement": "SELECT CustomerID, CompanyName FROM Customers ORDER BY CustomerID",
  "limit": 5,
  "offset": 5
}
```

