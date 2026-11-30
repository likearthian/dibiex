package database

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const adobeSparkTypesSection = "spark-types"

func (c *Client) loadAdobeColumnTypes(ctx context.Context, table Table, metadata *TableMetadata) {
	count := min(len(metadata.Columns), 256)
	if count == 0 {
		metadata.section(adobeSparkTypesSection, "loaded", "")
		return
	}
	expressions := make([]string, count)
	for i, col := range metadata.Columns[:count] {
		expressions[i] = "typeof(" + QuoteIdentifier(col.Name) + ") AS " + fmt.Sprintf("type_%d", i)
	}
	query := "SELECT " + strings.Join(expressions, ", ") + " FROM " + table.Reference(PostgreSQL) + " LIMIT 1"
	if len(query) > 1<<20 {
		metadata.section(adobeSparkTypesSection, "unavailable", "The Spark type query exceeds the catalog limit.")
		return
	}
	typeCtx, cancel := context.WithTimeout(ctx, 75*time.Second)
	defer cancel()
	result, err := c.catalogQuery(typeCtx, query)
	if err != nil {
		metadata.section(adobeSparkTypesSection, "unavailable", "Adobe Query Service could not return Spark types for this dataset.")
		return
	}
	if len(result.Rows) == 0 {
		metadata.section(adobeSparkTypesSection, "unavailable", "The dataset returned no rows for Spark type inspection.")
		return
	}
	addAdobeColumnTypes(metadata, result.Rows[0])
}

func addAdobeColumnTypes(metadata *TableMetadata, types []string) {
	complete := len(types) == len(metadata.Columns)
	remaining := CatalogLimit
	for i, raw := range types[:min(len(types), len(metadata.Columns))] {
		column := &metadata.Columns[i]
		limit := min(1024, remaining)
		p := sparkTypeParser{rest: strings.TrimSpace(raw), remaining: limit}
		node, err := p.parse(column.Name)
		if err != nil {
			complete = false
			continue
		}
		remaining -= limit - p.remaining
		column.SparkType = &node
	}
	if complete {
		metadata.section(adobeSparkTypesSection, "loaded", "")
	} else {
		metadata.section(adobeSparkTypesSection, "partial", "Some Spark types could not be loaded within the catalog limits.")
	}
}

func preserveAdobeColumnTypes(metadata *TableMetadata, previous TableMetadata) {
	if metadata.Sections[adobeSparkTypesSection].State != "unavailable" || len(metadata.Columns) != len(previous.Columns) {
		return
	}
	for i, col := range metadata.Columns {
		old := previous.Columns[i]
		if col.Name != old.Name || col.NativeType != old.NativeType {
			return
		}
	}
	for i := range metadata.Columns {
		metadata.Columns[i].SparkType = previous.Columns[i].SparkType
	}
}

func (p *sparkTypeParser) parse(name string) (Property, error) {
	node, err := p.readType(name, 0)
	if err != nil {
		return Property{}, err
	}
	if strings.TrimSpace(p.rest) != "" {
		return Property{}, fmt.Errorf("unexpected text after the Spark type")
	}
	return node, nil
}

type sparkTypeParser struct {
	rest      string
	remaining int
}

func (p *sparkTypeParser) take(prefix string) bool {
	p.rest = strings.TrimSpace(p.rest)
	if rest, ok := strings.CutPrefix(p.rest, prefix); ok {
		p.rest = rest
		return true
	}
	return false
}

func (p *sparkTypeParser) readType(name string, depth int) (Property, error) {
	if depth > 32 || p.remaining == 0 {
		return Property{}, fmt.Errorf("Spark type exceeds the inspector limit")
	}
	p.remaining--
	p.rest = strings.TrimSpace(p.rest)
	end := strings.IndexAny(p.rest, "<>,()")
	if end < 0 {
		end = len(p.rest)
	}
	value := strings.TrimSpace(p.rest[:end])
	if value == "" {
		return Property{}, fmt.Errorf("missing Spark type for %s", name)
	}
	node := Property{Name: name, Value: value}
	p.rest = p.rest[end:]
	if p.take("(") {
		parameters, rest, found := strings.Cut(p.rest, ")")
		if !found || strings.ContainsAny(parameters, "<>()") {
			return Property{}, fmt.Errorf("invalid Spark type parameters for %s", name)
		}
		node.Value += "(" + parameters + ")"
		p.rest = rest
		return node, nil
	}
	if !p.take("<") {
		return node, nil
	}
	switch strings.ToLower(value) {
	case "struct":
		if p.take(">") {
			return node, nil
		}
		for {
			field, err := p.readFieldName()
			if err != nil {
				return Property{}, err
			}
			child, err := p.readType(field, depth+1)
			if err != nil {
				return Property{}, err
			}
			node.Children = append(node.Children, child)
			if !p.take(",") {
				break
			}
		}
	case "array", "map":
		names := []string{"Element"}
		if strings.EqualFold(value, "map") {
			names = []string{"Key", "Value"}
		}
		for i, label := range names {
			if i > 0 && !p.take(",") {
				return Property{}, fmt.Errorf("missing map value type")
			}
			child, err := p.readType(label, depth+1)
			if err != nil {
				return Property{}, err
			}
			node.Children = append(node.Children, child)
		}
	default:
		return Property{}, fmt.Errorf("unsupported Spark container type %s", value)
	}
	if !p.take(">") {
		return Property{}, fmt.Errorf("unclosed Spark type for %s", name)
	}
	return node, nil
}

func (p *sparkTypeParser) readFieldName() (string, error) {
	if !p.take("`") {
		end := strings.IndexAny(p.rest, ":<>,")
		if end > 0 && p.rest[end] == ':' {
			name := strings.TrimSpace(p.rest[:end])
			p.rest = p.rest[end+1:]
			if name != "" {
				return name, nil
			}
		}
		return "", fmt.Errorf("invalid Spark struct field")
	}
	var name strings.Builder
	for {
		part, rest, found := strings.Cut(p.rest, "`")
		if !found {
			return "", fmt.Errorf("unclosed quoted Spark struct field")
		}
		name.WriteString(part)
		p.rest = rest
		if !strings.HasPrefix(p.rest, "`") {
			break
		}
		name.WriteByte('`')
		p.rest = p.rest[1:]
	}
	if !p.take(":") {
		return "", fmt.Errorf("missing Spark struct field type")
	}
	return name.String(), nil
}
