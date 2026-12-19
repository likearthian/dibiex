package database

import (
	"errors"

	"cloud.google.com/go/bigquery"
)

// BigQueryExportRowSize estimates retained memory including nested values and binary payloads.
func BigQueryExportRowSize(row []bigquery.Value) (int, error) {
	size := 0
	for _, value := range row {
		cell := bigQueryValueSize(value)
		if cell > ExportCellBytes {
			return 0, errors.New("export cell exceeds 16 MiB")
		}
		size += cell
		if size > ExportRowBytes {
			return 0, errors.New("export row exceeds 32 MiB")
		}
	}
	return size, nil
}

func bigQueryValueSize(value bigquery.Value) int {
	const valueOverhead = 64
	switch v := value.(type) {
	case string:
		return valueOverhead + len(v)
	case []byte:
		return valueOverhead + len(v)
	case []bigquery.Value:
		size := valueOverhead
		for _, child := range v {
			size += bigQueryValueSize(child)
			if size > ExportCellBytes {
				break
			}
		}
		return size
	default:
		return valueOverhead
	}
}

// BigQueryExportRowText uses the same formatting as the text export for grid filters.
func BigQueryExportRowText(row []bigquery.Value) ([]string, error) {
	return exportRow(row)
}
