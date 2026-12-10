package database

import "context"

// FirstPrimaryKeyColumn returns the first column in the declared primary key order.
func (c *Client) FirstPrimaryKeyColumn(ctx context.Context, table Table) (string, error) {
	if c.config.IsAdobeQueryService() {
		return "", nil
	}
	schema, name := sqlLiteral(table.Schema), sqlLiteral(table.Name)
	var query string
	switch c.Engine() {
	case SQLite:
		if table.Schema == "" {
			schema = "'main'"
		}
		query = "SELECT name FROM pragma_table_xinfo(" + name + ", " + schema + ") WHERE pk = 1"
	case PostgreSQL:
		query = `SELECT a.attname
FROM pg_catalog.pg_constraint AS k
JOIN pg_catalog.pg_class AS t ON t.oid = k.conrelid
JOIN pg_catalog.pg_namespace AS n ON n.oid = t.relnamespace
JOIN pg_catalog.pg_attribute AS a ON a.attrelid = t.oid AND a.attnum = k.conkey[1]
WHERE k.contype = 'p' AND n.nspname = ` + schema + " AND t.relname = " + name + " LIMIT 1"
	case MySQL:
		query = `SELECT COLUMN_NAME FROM information_schema.KEY_COLUMN_USAGE
WHERE CONSTRAINT_NAME = 'PRIMARY' AND ORDINAL_POSITION = 1
  AND TABLE_SCHEMA = ` + mysqlLiteral(table.Schema) + " AND TABLE_NAME = " + mysqlLiteral(table.Name) + " LIMIT 1"
	case BigQuery:
		resource, err := c.bqAPI.Tables.Get(table.Project, table.Schema, table.Name).
			Fields("tableConstraints/primaryKey/columns").Context(ctx).Do()
		if err != nil {
			return "", err
		}
		if keys := resource.TableConstraints; keys != nil && keys.PrimaryKey != nil && len(keys.PrimaryKey.Columns) > 0 {
			return keys.PrimaryKey.Columns[0], nil
		}
		return "", nil
	default:
		return "", nil
	}
	result, err := c.catalogQuery(ctx, query)
	if err != nil || len(result.Rows) == 0 {
		return "", err
	}
	return result.Rows[0][0], nil
}
