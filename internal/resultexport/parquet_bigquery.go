package resultexport

import (
	"context"
	"fmt"
	"io"
	"math/big"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/civil"
	"dibiex/internal/database"
	"github.com/apache/arrow/go/v15/arrow"
	"github.com/apache/arrow/go/v15/arrow/array"
	"github.com/apache/arrow/go/v15/arrow/decimal128"
	"github.com/apache/arrow/go/v15/arrow/decimal256"
	"github.com/apache/arrow/go/v15/arrow/memory"
	"github.com/apache/arrow/go/v15/parquet"
	"github.com/apache/arrow/go/v15/parquet/pqarrow"
)

func bigQueryArrowFields(fields bigquery.Schema) ([]arrow.Field, error) {
	result := make([]arrow.Field, len(fields))
	seen := make(map[string]bool, len(fields))
	for i, field := range fields {
		if field.Name == "" || seen[field.Name] {
			return nil, fmt.Errorf("Parquet requires unique, nonempty field names, including inside records: %q", field.Name)
		}
		seen[field.Name] = true
		typ, err := bigQueryArrowType(field)
		if err != nil {
			return nil, fmt.Errorf("field %q: %w", field.Name, err)
		}
		result[i] = arrow.Field{Name: field.Name, Type: typ, Nullable: !field.Required && !field.Repeated}
	}
	return result, nil
}

func bigQueryArrowType(field *bigquery.FieldSchema) (arrow.DataType, error) {
	var typ arrow.DataType
	switch field.Type {
	case bigquery.RecordFieldType:
		fields, err := bigQueryArrowFields(field.Schema)
		if err != nil {
			return nil, err
		}
		if len(fields) == 0 {
			return nil, fmt.Errorf("Parquet cannot encode an empty record")
		}
		typ = arrow.StructOf(fields...)
	case bigquery.StringFieldType:
		typ = arrow.BinaryTypes.String
	case bigquery.BytesFieldType:
		typ = arrow.BinaryTypes.Binary
	case bigquery.IntegerFieldType:
		typ = arrow.PrimitiveTypes.Int64
	case bigquery.FloatFieldType:
		typ = arrow.PrimitiveTypes.Float64
	case bigquery.BooleanFieldType:
		typ = arrow.FixedWidthTypes.Boolean
	case bigquery.DateFieldType:
		typ = arrow.FixedWidthTypes.Date32
	case bigquery.TimeFieldType:
		typ = arrow.FixedWidthTypes.Time64us
	case bigquery.DateTimeFieldType:
		typ = &arrow.TimestampType{Unit: arrow.Microsecond}
	case bigquery.TimestampFieldType:
		typ = &arrow.TimestampType{Unit: arrow.Microsecond, TimeZone: "UTC"}
	case bigquery.NumericFieldType, bigquery.BigNumericFieldType:
		precision, scale := int32(field.Precision), int32(field.Scale)
		if field.Type == bigquery.NumericFieldType {
			if precision == 0 {
				precision, scale = 38, 9
			}
			typ = &arrow.Decimal128Type{Precision: precision, Scale: scale}
		} else {
			if precision == 0 {
				precision, scale = 76, 38
			}
			typ = &arrow.Decimal256Type{Precision: precision, Scale: scale}
		}
	default:
		return nil, fmt.Errorf("BigQuery type %s has no supported typed Parquet mapping. Cast the field explicitly in SQL to export it", field.Type)
	}
	if field.Repeated {
		typ = arrow.ListOfNonNullable(typ)
	}
	return typ, nil
}

func appendBigQueryValue(builder array.Builder, value bigquery.Value) error {
	if list, ok := builder.(*array.ListBuilder); ok {
		items, ok := value.([]bigquery.Value)
		if value != nil && !ok {
			return fmt.Errorf("expected a repeated value, got %T", value)
		}
		list.Append(true)
		for _, item := range items {
			if item == nil {
				return fmt.Errorf("BigQuery array contains a NULL element")
			}
			if err := appendBigQueryValue(list.ValueBuilder(), item); err != nil {
				return err
			}
		}
		return nil
	}
	if value == nil {
		builder.AppendNull()
		return nil
	}
	switch b := builder.(type) {
	case *array.StructBuilder:
		values := value.([]bigquery.Value)
		fields := b.Type().(*arrow.StructType).Fields()
		if len(values) != len(fields) {
			return fmt.Errorf("record value does not match its schema")
		}
		b.Append(true)
		for i, field := range fields {
			if err := appendBigQueryField(b.FieldBuilder(i), field, values[i]); err != nil {
				return err
			}
		}
	case *array.StringBuilder:
		b.Append(value.(string))
	case *array.BinaryBuilder:
		b.Append(value.([]byte))
	case *array.Int64Builder:
		b.Append(value.(int64))
	case *array.Float64Builder:
		b.Append(value.(float64))
	case *array.BooleanBuilder:
		b.Append(value.(bool))
	case *array.Date32Builder:
		b.Append(arrow.Date32FromTime(value.(civil.Date).In(time.UTC)))
	case *array.Time64Builder:
		t := value.(civil.Time)
		b.Append(arrow.Time64(int64(t.Hour*3600+t.Minute*60+t.Second)*1_000_000 + int64(t.Nanosecond/1000)))
	case *array.TimestampBuilder:
		switch t := value.(type) {
		case civil.DateTime:
			b.Append(arrow.Timestamp(t.In(time.UTC).UnixMicro()))
		case time.Time:
			b.Append(arrow.Timestamp(t.UnixMicro()))
		default:
			return fmt.Errorf("expected a timestamp or datetime, got %T", value)
		}
	case *array.Decimal128Builder:
		typ := b.Type().(*arrow.Decimal128Type)
		scaled, err := scaleBigQueryDecimal(value.(*big.Rat), typ.Precision, typ.Scale)
		if err != nil {
			return err
		}
		b.Append(decimal128.FromBigInt(scaled))
	case *array.Decimal256Builder:
		typ := b.Type().(*arrow.Decimal256Type)
		scaled, err := scaleBigQueryDecimal(value.(*big.Rat), typ.Precision, typ.Scale)
		if err != nil {
			return err
		}
		b.Append(decimal256.FromBigInt(scaled))
	default:
		return fmt.Errorf("unsupported Arrow builder %T", builder)
	}
	return nil
}

func appendBigQueryField(builder array.Builder, field arrow.Field, value bigquery.Value) error {
	if value == nil && !field.Nullable && field.Type.ID() != arrow.LIST {
		return fmt.Errorf("required Parquet field %q contains NULL", field.Name)
	}
	if err := appendBigQueryValue(builder, value); err != nil {
		return fmt.Errorf("field %q: %w", field.Name, err)
	}
	return nil
}

func scaleBigQueryDecimal(value *big.Rat, precision, scale int32) (*big.Int, error) {
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	scaled := new(big.Rat).Mul(value, new(big.Rat).SetInt(factor))
	if !scaled.IsInt() || len(new(big.Int).Abs(scaled.Num()).String()) > int(precision) {
		return nil, fmt.Errorf("value does not fit Parquet DECIMAL(%d,%d)", precision, scale)
	}
	return scaled.Num(), nil
}

func writeBigQueryParquet(ctx context.Context, out io.Writer, d Data, o Options) (err error) {
	fields, err := bigQueryArrowFields(d.BigQuerySchema)
	if err != nil {
		return err
	}
	schema := arrow.NewSchema(fields, nil)
	writer, err := pqarrow.NewFileWriter(schema, out, parquet.NewWriterProperties(parquet.WithCompression(parquetCodecs[o.Compression])), pqarrow.DefaultWriterProps())
	if err != nil {
		return err
	}
	defer func() {
		closeErr := writer.Close()
		if err == nil {
			err = closeErr
		}
	}()
	builder := array.NewRecordBuilder(memory.DefaultAllocator, schema)
	defer builder.Release()
	rows, batchBytes := 0, 0
	flush := func() error {
		if rows == 0 {
			return nil
		}
		record := builder.NewRecord()
		defer record.Release()
		rows, batchBytes = 0, 0
		return writer.Write(record)
	}
	next := d.NextBigQuery
	if next == nil {
		index := 0
		next = func() ([]bigquery.Value, error) {
			if index == len(d.BigQueryRows) {
				return nil, io.EOF
			}
			row := d.BigQueryRows[index]
			index++
			return row, nil
		}
	}
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		row, err := next()
		if err == io.EOF {
			return flush()
		}
		if err != nil {
			return err
		}
		if row == nil {
			return fmt.Errorf("native values for a loaded row exceed the result memory limit. Choose All query rows to export it")
		}
		if len(row) != len(fields) {
			return fmt.Errorf("BigQuery row does not match its Parquet schema")
		}
		size, err := database.BigQueryExportRowSize(row)
		if err != nil {
			return err
		}
		if batchBytes+size > 8<<20 {
			if err := flush(); err != nil {
				return err
			}
		}
		for i, field := range fields {
			if err := appendBigQueryField(builder.Field(i), field, row[i]); err != nil {
				return err
			}
		}
		rows++
		batchBytes += size
		if rows >= 1000 {
			if err := flush(); err != nil {
				return err
			}
		}
	}
}
