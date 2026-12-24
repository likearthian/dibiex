package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"sort"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"google.golang.org/api/iterator"
)

func formatCell(value any) string {
	text := formatCellText(value)
	if len(text) > MaxInteractiveCellBytes {
		text = strings.ToValidUTF8(text[:MaxInteractiveCellBytes], "") + "…"
	}
	return text
}

func formatCellText(value any) string {
	var text string
	switch v := value.(type) {
	case nil:
		text = "NULL"
	case []byte:
		text = fmt.Sprintf("<BLOB %d bytes>", len(v))
	case time.Time:
		text = v.Format(time.RFC3339Nano)
	case *big.Rat:
		text = strings.TrimRight(strings.TrimRight(v.FloatString(38), "0"), ".")
	case []bigquery.Value, map[string]bigquery.Value:
		data, err := json.Marshal(v)
		if err == nil {
			text = string(data)
		} else {
			text = fmt.Sprint(v)
		}
	default:
		text = fmt.Sprint(v)
	}
	return text
}
func (c *Client) bigQueryQuery(statement string) *bigquery.Query {
	q := c.bq.Query(statement)
	q.UseLegacySQL = false
	if c.config.Dataset != "" {
		q.DefaultProjectID, q.DefaultDatasetID = c.config.dataProject(), c.config.Dataset
	}
	q.Location = c.config.Location
	q.MaxBytesBilled = c.config.MaxBytesBilled
	return q
}
func (c *Client) startBigQuery(ctx context.Context, statement string) (*bigquery.Job, error) {
	return c.bigQueryQuery(statement).Run(ctx)
}

func (c *Client) EstimateBigQuery(ctx context.Context, statement string) (*int64, error) {
	q := c.bigQueryQuery(statement)
	q.DryRun = true
	// Keep the scan estimate independent of the billing cap on the live job.
	q.MaxBytesBilled = 0
	job, err := q.Run(ctx)
	if err != nil {
		return nil, err
	}
	status := job.LastStatus()
	if status == nil {
		return nil, nil
	}
	if err := status.Err(); err != nil {
		return nil, err
	}
	if status.Statistics == nil {
		return nil, nil
	}
	return &status.Statistics.TotalBytesProcessed, nil
}
func cancelBigQueryOnError(ctx context.Context, job *bigquery.Job) {
	if ctx.Err() == nil {
		return
	}
	cancelCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = job.Cancel(cancelCtx)
}
func (c *Client) queryBigQuery(ctx context.Context, statement string) (out Result, err error) {
	return c.queryBigQueryBounded(ctx, statement, MaxRows, MaxInteractiveCellBytes, maxResultBytes)
}

func (c *Client) queryBigQueryBounded(ctx context.Context, statement string, maxRows, cellBytes, resultBytes int) (out Result, err error) {
	start := time.Now()
	defer func() { out.Elapsed = time.Since(start) }()
	job, err := c.startBigQuery(ctx, statement)
	if err != nil {
		return out, fmt.Errorf("start BigQuery job: %w", err)
	}
	defer cancelBigQueryOnError(ctx, job)
	rows, err := job.Read(ctx)
	if err != nil {
		return out, fmt.Errorf("read BigQuery job: %w", err)
	}
	rows.PageInfo().MaxSize = MaxRows + 1
	if cellBytes == MaxInteractiveCellBytes {
		out.BigQuerySchema = rows.Schema
	}
	rawBytes := 0
	for _, field := range rows.Schema {
		if field.Type == bigquery.RecordFieldType && cellBytes == MaxInteractiveCellBytes {
			if out.RecordFields == nil {
				out.RecordFields = make(map[int][]ResultField)
			}
			out.RecordFields[len(out.Columns)] = bigQueryResultFields(field.Schema)
		}
		out.Columns = append(out.Columns, field.Name)
		kind := string(field.Type)
		if field.Repeated {
			kind += "[]"
		}
		out.ColumnTypes = append(out.ColumnTypes, kind)
	}
	totalBytes := 0
	for {
		var values []bigquery.Value
		err = rows.Next(&values)
		if err == iterator.Done {
			return out, nil
		}
		if err != nil {
			return out, fmt.Errorf("read BigQuery rows: %w", err)
		}
		if len(out.Rows) == maxRows {
			out.Truncated = true
			return out, nil
		}
		row := make([]string, len(values))
		nulls := make([]bool, len(values))
		for i, v := range values {
			nulls[i] = v == nil
			if cellBytes == MaxInteractiveCellBytes {
				row[i] = formatCell(v)
			} else {
				if v == nil {
					row[i] = "NULL"
				} else {
					row[i] = fmt.Sprint(v)
				}
				if len(row[i]) > cellBytes {
					return out, fmt.Errorf("schema metadata cell exceeds the 1 MiB limit")
				}
			}
			totalBytes += len(row[i])
		}
		if totalBytes > resultBytes {
			out.Truncated = true
			return out, nil
		}
		if out.BigQuerySchema != nil {
			size, sizeErr := BigQueryExportRowSize(values)
			if sizeErr != nil || rawBytes+size > resultBytes {
				out.BigQueryRows = append(out.BigQueryRows, nil)
			} else {
				rawBytes += size
				out.BigQueryRows = append(out.BigQueryRows, values)
			}
		}
		out.Rows = append(out.Rows, row)
		out.Nulls = append(out.Nulls, nulls)
	}
}

func bigQueryResultFields(schema bigquery.Schema) []ResultField {
	fields := make([]ResultField, 0, len(schema))
	for _, source := range schema {
		field := ResultField{Name: source.Name, Type: string(source.Type)}
		if source.Repeated {
			field.Type += "[]"
		}
		if source.Type == bigquery.RecordFieldType {
			field.Fields = bigQueryResultFields(source.Schema)
		}
		fields = append(fields, field)
	}
	return fields
}

// ErrBigQueryDatasetTooLarge indicates that the dataset needs paged browsing.
var ErrBigQueryDatasetTooLarge = errors.New("dataset exceeds the 10,000 object display limit")

func (c *Client) bigQueryTables(ctx context.Context, schema Schema) ([]Table, error) {
	var out []Table
	token := ""
	for {
		tables, next, err := c.bigQueryTablePage(ctx, schema, token, MaxRows, true)
		if err != nil {
			return nil, err
		}
		if len(out)+len(tables) > CatalogLimit || len(out)+len(tables) == CatalogLimit && next != "" {
			return nil, ErrBigQueryDatasetTooLarge
		}
		out = append(out, tables...)
		if next == "" {
			break
		}
		token = next
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// BigQueryTablePreview returns a bounded preview and whether the dataset has more objects.
func (c *Client) BigQueryTablePreview(ctx context.Context, schema Schema, size int) ([]Table, bool, error) {
	if c.bqAPI == nil || size < 1 || size > MaxRows {
		return nil, false, fmt.Errorf("invalid BigQuery table preview request")
	}
	tables, next, err := c.bigQueryTablePage(ctx, schema, "", size, false)
	return tables, next != "", err
}

func (c *Client) bigQueryTablePage(ctx context.Context, schema Schema, token string, size int, fullCatalog bool) ([]Table, string, error) {
	page, err := c.bqAPI.Tables.List(schema.Project, schema.Name).Context(ctx).MaxResults(int64(size)).PageToken(token).Do()
	if err != nil {
		return nil, "", fmt.Errorf("list BigQuery tables: %w", err)
	}
	if fullCatalog && page.TotalItems > CatalogLimit {
		return nil, "", ErrBigQueryDatasetTooLarge
	}
	tables := make([]Table, 0, len(page.Tables))
	for _, table := range page.Tables {
		ref := table.TableReference
		if ref == nil {
			continue
		}
		partition := bigQueryPartition(table.TimePartitioning, table.RangePartitioning, table.RequirePartitionFilter)
		kind := bigQueryKind(table.Type, partition)
		var clustering []string
		if table.Clustering != nil {
			clustering = table.Clustering.Fields
		}
		tables = append(tables, Table{Project: ref.ProjectId, Schema: ref.DatasetId, Name: ref.TableId, Kind: kind, Partition: partition, Clustering: clustering})
	}
	return tables, page.NextPageToken, nil
}

// SearchBigQueryTables searches table and view names through the catalog API.
// It keeps only the requested matches and uses one bounded response at a time.
func (c *Client) SearchBigQueryTables(ctx context.Context, schema Schema, query string, limit int) ([]Table, bool, error) {
	return c.findBigQueryTables(ctx, schema, query, limit, strings.Contains)
}

// CompleteBigQueryTables finds a bounded number of catalog names with the given prefix.
func (c *Client) CompleteBigQueryTables(ctx context.Context, schema Schema, prefix string, limit int) ([]Table, error) {
	tables, _, err := c.findBigQueryTables(ctx, schema, prefix, limit, strings.HasPrefix)
	return tables, err
}

func (c *Client) findBigQueryTables(ctx context.Context, schema Schema, query string, limit int, matchesName func(string, string) bool) ([]Table, bool, error) {
	query = strings.ToLower(strings.TrimSpace(query))
	if c.bqAPI == nil || limit < 1 || limit > MaxRows || query == "" {
		return nil, false, fmt.Errorf("invalid BigQuery table search")
	}
	var matches []Table
	token := ""
	for {
		tables, next, err := c.bigQueryTablePage(ctx, schema, token, MaxRows, false)
		if err != nil {
			return nil, false, err
		}
		for _, table := range tables {
			if matchesName(strings.ToLower(table.Name), query) {
				if len(matches) == limit {
					return matches, true, nil
				}
				matches = append(matches, table)
			}
		}
		if next == "" {
			return matches, false, nil
		}
		token = next
	}
}
