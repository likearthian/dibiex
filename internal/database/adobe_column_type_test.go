package database

import (
	"reflect"
	"strings"
	"testing"
)

func TestParseAdobeColumnType(t *testing.T) {
	raw := "struct<buyIntent:struct<price:decimal(14,2),`field:name`:string>,identities:map<string,array<struct<id:string,primary:boolean>>>,empty:struct<>>"
	parser := sparkTypeParser{rest: raw, remaining: 1024}
	got, err := parser.parse("_ptindosattbk")
	want := Property{Name: "_ptindosattbk", Value: "struct", Children: []Property{
		{Name: "buyIntent", Value: "struct", Children: []Property{{Name: "price", Value: "decimal(14,2)"}, {Name: "field:name", Value: "string"}}},
		{Name: "identities", Value: "map", Children: []Property{
			{Name: "Key", Value: "string"},
			{Name: "Value", Value: "array", Children: []Property{{Name: "Element", Value: "struct", Children: []Property{{Name: "id", Value: "string"}, {Name: "primary", Value: "boolean"}}}}},
		}},
		{Name: "empty", Value: "struct"},
	}}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("parsed type = %#v, error = %v", got, err)
	}
	for _, invalid := range []string{"struct<a:>", "map<string>", "array<string>junk", strings.Repeat("array<", 40) + "int" + strings.Repeat(">", 40)} {
		parser := sparkTypeParser{rest: invalid, remaining: 1024}
		if _, err := parser.parse("column"); err == nil {
			t.Errorf("accepted invalid or over-limit type %q", invalid)
		}
	}
}

func TestAdobeColumnTypesKeepBasicMetadataOnPartialResult(t *testing.T) {
	m := TableMetadata{Columns: []Column{
		{Name: "_ptindosattbk", NativeType: "71"},
		{Name: "identityMap", NativeType: "81"},
	}}
	addAdobeColumnTypes(&m, []string{"struct<buyIntent:struct<offerType:string>>", "map<string>"})
	first, second := m.Columns[0], m.Columns[1]
	if m.Sections[adobeSparkTypesSection].State != "partial" || first.SparkType == nil ||
		first.SparkType.Children[0].Name != "buyIntent" || second.SparkType != nil || second.NativeType != "81" {
		t.Fatal("partial Spark metadata did not preserve the wire columns")
	}
}
