package resultexport

import (
	"bytes"
	"context"
	"io"
	"math/big"
	"testing"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"github.com/apache/arrow/go/v15/arrow"
	"github.com/apache/arrow/go/v15/arrow/array"
	"github.com/apache/arrow/go/v15/arrow/memory"
	"github.com/apache/arrow/go/v15/parquet/file"
	"github.com/apache/arrow/go/v15/parquet/pqarrow"
)

func TestBigQueryParquetRoundTrip(t *testing.T) {
	schema := bigquery.Schema{
		{Name: "id", Type: bigquery.IntegerFieldType, Required: true},
		{Name: "data", Type: bigquery.RecordFieldType, Schema: bigquery.Schema{
			{Name: "scores", Type: bigquery.FloatFieldType, Repeated: true},
			{Name: "events", Type: bigquery.RecordFieldType, Repeated: true, Schema: bigquery.Schema{
				{Name: "active", Type: bigquery.BooleanFieldType},
				{Name: "payload", Type: bigquery.BytesFieldType},
			}},
		}},
		{Name: "amount", Type: bigquery.NumericFieldType},
		{Name: "large_amount", Type: bigquery.BigNumericFieldType},
		{Name: "day", Type: bigquery.DateFieldType},
		{Name: "clock", Type: bigquery.TimeFieldType},
		{Name: "local", Type: bigquery.DateTimeFieldType},
		{Name: "instant", Type: bigquery.TimestampFieldType},
		{Name: "label", Type: bigquery.StringFieldType},
	}
	day := civil.Date{Year: 2026, Month: time.December, Day: 19}
	clock := civil.Time{Hour: 2, Minute: 34, Second: 56, Nanosecond: 123456000}
	local := civil.DateTime{Date: day, Time: clock}
	instant := local.In(time.UTC)
	rows := [][]bigquery.Value{
		{int64(9007199254740993), []bigquery.Value{
			[]bigquery.Value{1.25, 2.5},
			[]bigquery.Value{[]bigquery.Value{true, []byte{0, 255}}, []bigquery.Value{nil, []byte{}}},
		}, big.NewRat(1, 8), big.NewRat(-1, 8), day, clock, local, instant, "NULL"},
		{int64(2), nil, nil, nil, nil, nil, nil, nil, nil},
		{int64(3), []bigquery.Value{nil, []bigquery.Value{}}, nil, nil, nil, nil, nil, nil, ""},
	}
	for _, mode := range []string{"loaded", "streamed"} {
		t.Run(mode, func(t *testing.T) {
			ctx := context.Background()
			d := Data{BigQuerySchema: schema}
			for _, field := range schema {
				d.Columns = append(d.Columns, field.Name)
			}
			if mode == "loaded" {
				d.BigQueryRows = rows
			} else {
				index := 0
				d.NextBigQuery = func() ([]bigquery.Value, error) {
					if index == len(rows) {
						return nil, io.EOF
					}
					row := rows[index]
					index++
					return row, nil
				}
			}
			var out bytes.Buffer
			if err := Write(ctx, &out, d, Options{Format: "Parquet", Compression: "Snappy"}); err != nil {
				t.Fatal(err)
			}
			raw, err := file.NewParquetReader(bytes.NewReader(out.Bytes()))
			if err != nil {
				t.Fatal(err)
			}
			defer raw.Close()
			reader, err := pqarrow.NewFileReader(raw, pqarrow.ArrowReadProperties{}, memory.DefaultAllocator)
			if err != nil {
				t.Fatal(err)
			}
			table, err := reader.ReadTable(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer table.Release()
			types := []arrow.Type{arrow.INT64, arrow.STRUCT, arrow.DECIMAL128, arrow.DECIMAL256, arrow.DATE32, arrow.TIME64, arrow.TIMESTAMP, arrow.TIMESTAMP, arrow.STRING}
			for i, want := range types {
				if got := table.Schema().Field(i).Type.ID(); got != want {
					t.Fatalf("field %d type = %s, want %s", i, got, want)
				}
			}
			for i, want := range []string{
				"9007199254740993",
				"",
				"",
				"",
				"2026-12-19",
				"",
				"",
				"",
				"NULL",
			} {
				col := table.Column(i).Data().Chunk(0)
				if want != "" && col.ValueStr(0) != want {
					t.Errorf("column %d = %q, want %q", i, col.ValueStr(0), want)
				}
				if i != 0 && !col.IsNull(1) {
					t.Errorf("column %d lost its NULL", i)
				}
			}
			numeric := table.Column(2).Data().Chunk(0).(*array.Decimal128).Value(0).BigInt()
			bigNumeric := table.Column(3).Data().Chunk(0).(*array.Decimal256).Value(0).BigInt()
			wantBig, _ := new(big.Int).SetString("-12500000000000000000000000000000000000", 10)
			if numeric.Cmp(big.NewInt(125000000)) != 0 || bigNumeric.Cmp(wantBig) != 0 {
				t.Fatalf("decimal values changed: %s, %s", numeric, bigNumeric)
			}
			record := table.Column(1).Data().Chunk(0).(*array.Struct)
			scores := record.Field(0).(*array.List)
			events := record.Field(1).(*array.List)
			for _, list := range []*array.List{scores, events} {
				start, end := list.ValueOffsets(0)
				if end-start != 2 {
					t.Fatalf("repeated values changed: %v", list)
				}
				start, end = list.ValueOffsets(2)
				if list.IsNull(2) || end != start {
					t.Fatalf("empty array changed: %v", list)
				}
			}
			if got := scores.ListValues().(*array.Float64).Value(1); got != 2.5 {
				t.Fatalf("repeated scalar changed: %v", got)
			}
			event := events.ListValues().(*array.Struct)
			active := event.Field(0).(*array.Boolean)
			payload := event.Field(1).(*array.Binary)
			if !active.Value(0) || !active.IsNull(1) || !bytes.Equal(payload.Value(0), []byte{0, 255}) || payload.IsNull(1) || len(payload.Value(1)) != 0 {
				t.Fatalf("nested record values changed: %v", event)
			}
		})
	}
}
