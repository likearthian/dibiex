package app

import (
	"strings"
	"testing"
	"time"

	"dibiex/internal/database"

	"github.com/egoist/mygo/ui"
)

func TestSQLHoverAt(t *testing.T) {
	schemas, metadata := completionFixture()

	adobeTable := database.Table{Name: "ioh_buy_intent_event_dataset", Kind: "table"}
	adobeSchemas := []database.Schema{{Loaded: true, Tables: []database.Table{adobeTable}}}
	adobeMeta := map[string]database.TableMetadata{
		adobeTable.ID(): {Columns: []database.Column{
			{Name: "_ptindosattbk", Type: "81", SparkType: &database.Property{Value: "struct", Children: []database.Property{
				{Name: "offerRequest", Value: "array", Children: []database.Property{{Name: "Element", Value: "struct", Children: []database.Property{
					{Name: "offerId", Value: "string"},
					{Name: "meta", Value: "struct", Children: []database.Property{{Name: "source", Value: "string"}}},
				}}}},
			}}},
		}},
	}

	for _, tc := range []struct {
		name     string
		sql      string
		engine   database.Engine
		adobe    bool
		schemas  []database.Schema
		metadata map[string]database.TableMetadata
		want     string
	}{
		{
			name:   "spark sql function with signature",
			sql:    "SELECT FROM_UTC_TIME|STAMP(ts, 'Asia/Jakarta') FROM t",
			engine: database.PostgreSQL,
			adobe:  true,
			want:   "FROM_UTC_TIMESTAMP(timestamp, timezone)",
		},
		{
			name:   "spark sql function without signature",
			sql:    "SELECT XXHA|SH64(id) FROM t",
			engine: database.PostgreSQL,
			adobe:  true,
			want:   "XXHASH64(...)\nSpark SQL function",
		},
		{
			name:   "adobe sessionization function",
			sql:    "SELECT SESS_TIME|OUT(timestamp, 60) OVER (ORDER BY timestamp) FROM events",
			engine: database.PostgreSQL,
			adobe:  true,
			want:   "SESS_TIMEOUT(...)\nAdobe Query Service function",
		},
		{
			name:    "adobe dataset table hover",
			sql:     "SELECT * FROM ioh_buy_intent_event_|dataset",
			engine:  database.PostgreSQL,
			adobe:   true,
			schemas: adobeSchemas,
			want:    "table ioh_buy_intent_event_dataset",
		},
		{
			name:   "postgres function",
			sql:    "SELECT JSONB|_AGG(x) FROM t",
			engine: database.PostgreSQL,
			adobe:  false,
			want:   "JSONB_AGG(expression)",
		},
		{
			name:     "table hover",
			sql:      "SELECT id FROM public.use|rs",
			engine:   database.PostgreSQL,
			schemas:  schemas,
			metadata: metadata,
			want:     "table public.users\n3 columns",
		},
		{
			name:     "schema hover",
			sql:      "SELECT id FROM pub|lic.users",
			engine:   database.PostgreSQL,
			schemas:  schemas,
			metadata: metadata,
			want:     "schema public\n2 objects",
		},
		{
			name:     "alias hover",
			sql:      "SELECT |u.id FROM public.users u",
			engine:   database.PostgreSQL,
			schemas:  schemas,
			metadata: metadata,
			want:     "Relation alias u → public.users",
		},
		{
			name:     "qualified column hover",
			sql:      "SELECT u.i|d FROM public.users u",
			engine:   database.PostgreSQL,
			schemas:  schemas,
			metadata: metadata,
			want:     "u.id: integer",
		},
		{
			name:     "cte hover",
			sql:      "WITH active AS (SELECT id FROM users) SELECT * FROM act|ive",
			engine:   database.PostgreSQL,
			schemas:  schemas,
			metadata: metadata,
			want:     "CTE active",
		},
		{
			name:     "adobe array struct field hover",
			sql:      "SELECT e._ptindosattbk.offerRequest[0].meta.sou|rce FROM ioh_buy_intent_event_dataset e",
			engine:   database.PostgreSQL,
			adobe:    true,
			schemas:  adobeSchemas,
			metadata: adobeMeta,
			want:     "source: string",
		},
		{
			name:     "adobe array column hover",
			sql:      "SELECT _ptindosattbk.offerRe|quest FROM ioh_buy_intent_event_dataset",
			engine:   database.PostgreSQL,
			adobe:    true,
			schemas:  adobeSchemas,
			metadata: adobeMeta,
			want:     "_ptindosattbk.offerRequest: array<struct<offerId: string, meta: struct>>",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			offset := strings.IndexByte(tc.sql, '|')
			sql := strings.Replace(tc.sql, "|", "", 1)
			got := sqlHoverAt(sql, offset, tc.engine, tc.adobe, tc.schemas, tc.metadata)
			if got == nil || !strings.Contains(got.text, tc.want) {
				t.Fatalf("wanted hover containing %q, got %+v", tc.want, got)
			}
		})
	}
}

func TestBigQueryTableHoverQuotedPath(t *testing.T) {
	table := database.Table{Project: "my-project", Schema: "analytics", Name: "events", Kind: "table"}
	other := table
	other.Project = "other-project"
	schemas := []database.Schema{
		{Project: table.Project, Name: table.Schema, Tables: []database.Table{table}},
		{Project: other.Project, Name: other.Schema, Tables: []database.Table{other}},
	}
	metadata := map[string]database.TableMetadata{
		table.ID(): {Columns: []database.Column{{Name: "event_id"}}},
	}
	for _, ref := range []string{"`my-project.analytics.events`", "`my-project`.analytics.events"} {
		sql := "SELECT * FROM " + ref
		offset := strings.Index(sql, "events")
		got := sqlHoverAt(sql, offset, database.BigQuery, false, schemas, metadata)
		if got == nil || got.text != "table analytics.events\n1 columns" || got.start > offset || got.end != len(sql) {
			t.Fatalf("unexpected hover for %s: %+v", ref, got)
		}
	}
}

func TestSQLHoverNativeEditor(t *testing.T) {
	a := &App{}
	a.addQuery("SELECT COALESCE(NULL, 1)")
	v := ui.NewTester(func(c *ui.Context) { a.sqlEditor(c) }, 800, 400)
	v.Frame()
	r, ok := v.Find("SQL query editor")
	if !ok {
		t.Fatal("missing SQL editor")
	}
	v.Move(r.X+115, r.Y+10)
	v.Advance(time.Second)
	if !v.HasText("COALESCE") {
		t.Fatalf("missing native hover: %v", v.Texts())
	}
}

func TestSQLHoverCardView(t *testing.T) {
	hover := sqlHoverAt("SELECT FROM_UTC_TIMESTAMP(ts, 'Asia/Jakarta')", 10, database.PostgreSQL, true, nil, nil)
	if hover == nil || len(hover.spans) == 0 {
		t.Fatalf("expected highlighted hover spans, got %+v", hover)
	}
	v := ui.NewTester(func(c *ui.Context) { hoverCardView(c, hover) }, 500, 200)
	if !v.HasText("FROM_UTC_TIMESTAMP") || !v.HasText("Spark SQL function") {
		t.Fatalf("hover card did not render expected text: %v", v.Texts())
	}
}
