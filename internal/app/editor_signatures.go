package app

import (
	"fmt"
	"strings"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui"
)

type sqlDialect string

const (
	sqlDialectSQLite     sqlDialect = "SQLite"
	sqlDialectPostgreSQL sqlDialect = "PostgreSQL"
	sqlDialectMySQL      sqlDialect = "MySQL"
	sqlDialectBigQuery   sqlDialect = "BigQuery"
	sqlDialectSparkSQL   sqlDialect = "Spark SQL"
)

func sqlDialectFor(engine database.Engine, adobe bool) sqlDialect {
	if engine == database.PostgreSQL && adobe {
		return sqlDialectSparkSQL
	}
	switch engine {
	case database.SQLite:
		return sqlDialectSQLite
	case database.PostgreSQL:
		return sqlDialectPostgreSQL
	case database.MySQL:
		return sqlDialectMySQL
	case database.BigQuery:
		return sqlDialectBigQuery
	default:
		return sqlDialect(engine)
	}
}

type sqlFunctionSignature struct {
	name        string
	params      []string
	description string
	separator   string
	variadic    bool
	subscript   bool
}

func (s sqlFunctionSignature) label() string {
	separator := s.separator
	if separator == "" {
		separator = ", "
	}
	return s.name + "(" + strings.Join(s.params, separator) + ")"
}

// Curated common forms, not a server-discovered overload catalog. Sources:
// https://www.postgresql.org/docs/current/functions-string.html
// https://www.postgresql.org/docs/current/functions-aggregate.html
// https://www.sqlite.org/lang_corefunc.html
// https://www.sqlite.org/lang_aggfunc.html
// https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/string_functions
// https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/aggregate_functions
// https://docs.cloud.google.com/bigquery/docs/reference/standard-sql/conditional_expressions
// https://dev.mysql.com/doc/refman/8.4/en/string-functions.html
// https://dev.mysql.com/doc/refman/8.4/en/date-and-time-functions.html
// https://dev.mysql.com/doc/refman/8.4/en/json-functions.html
// https://spark.apache.org/docs/latest/api/sql/index.html
var sqlFunctionCatalog = func() map[sqlDialect]map[string]sqlFunctionSignature {
	catalog := map[sqlDialect]map[string]sqlFunctionSignature{}
	for _, dialect := range []sqlDialect{sqlDialectSQLite, sqlDialectPostgreSQL, sqlDialectMySQL, sqlDialectBigQuery, sqlDialectSparkSQL} {
		functions := map[string]sqlFunctionSignature{}
		add := func(name, params, description string) {
			var list []string
			if params != "" {
				list = strings.Split(params, "|")
			}
			functions[name] = sqlFunctionSignature{name: name, params: list, description: description}
		}
		add("COUNT", "expression or *", "Counts rows or non-NULL expressions.")
		add("SUM", "expression", "Adds non-NULL values.")
		add("AVG", "expression", "Averages non-NULL values.")
		add("MIN", "expression", "Returns the smallest non-NULL value.")
		add("MAX", "expression", "Returns the largest non-NULL value.")
		add("COALESCE", "value|...", "Returns the first non-NULL value.")
		add("NULLIF", "value1|value2", "Returns NULL when the values are equal.")
		add("LOWER", "string", "Converts text to lowercase.")
		add("UPPER", "string", "Converts text to uppercase.")
		add("LENGTH", "value", "Returns the length of the value.")
		add("SUBSTR", "value|start|[length]", "Returns part of a string; positions start at 1.")
		add("REPLACE", "value|search|replacement", "Replaces matching substrings.")
		add("TRIM", "value|[characters]", "Trims characters from both ends.")
		add("CAST", "expression|type", "Converts an expression to a type.")
		cast := functions["CAST"]
		cast.separator = " AS "
		functions["CAST"] = cast
		if dialect == sqlDialectSQLite {
			add("IFNULL", "value|fallback", "Returns the fallback when value is NULL.")
			add("GROUP_CONCAT", "expression|[separator]", "Concatenates non-NULL values; the default separator is a comma.")
			add("TOTAL", "expression", "Adds non-NULL values, returning 0.0 for no input.")
			add("JSON_EXTRACT", "json|path|...", "Extracts values at JSON paths.")
		}
		if dialect == sqlDialectPostgreSQL {
			add("STRING_AGG", "value|delimiter", "Concatenates non-NULL input values with a delimiter.")
			add("ARRAY_AGG", "expression", "Collects input values into an array.")
			add("JSONB_AGG", "expression", "Collects input values into a JSONB array.")
			add("JSONB_BUILD_OBJECT", "key|value|...", "Builds a JSONB object from alternating keys and values.")
		}
		if dialect == sqlDialectMySQL {
			add("IFNULL", "value|fallback", "Returns the fallback when value is NULL.")
			add("IF", "condition|true_result|else_result", "Chooses a result based on a condition.")
			add("CONCAT", "value|...", "Concatenates values; a NULL argument makes the result NULL.")
			add("CONCAT_WS", "separator|value|...", "Concatenates values with a separator, skipping NULL values.")
			add("GROUP_CONCAT", "expression|[separator]", "Concatenates non-NULL values with a comma by default.")
			add("DATE_FORMAT", "date|format", "Formats a date with MySQL format specifiers.")
			add("STR_TO_DATE", "string|format", "Parses a date from a string using MySQL format specifiers.")
			add("NOW", "", "Returns the current date and time.")
			add("CURDATE", "", "Returns the current date.")
			add("JSON_EXTRACT", "json|path|...", "Extracts values at JSON paths.")
			add("JSON_UNQUOTE", "json_value", "Unquotes a JSON string value.")
			add("REGEXP_LIKE", "value|regexp|[match_type]", "Tests whether a regular expression matches the value.")
		}
		if dialect == sqlDialectBigQuery {
			add("IF", "condition|true_result|else_result", "Chooses a result based on a condition.")
			add("IFNULL", "value|fallback", "Returns the fallback when value is NULL.")
			add("COUNTIF", "condition", "Counts TRUE conditions.")
			add("STRING_AGG", "expression|[delimiter]", "Concatenates non-NULL values; the default delimiter is a comma.")
			add("ARRAY_AGG", "expression", "Collects input values into an array.")
			add("REGEXP_CONTAINS", "value|regexp", "Tests whether a regular expression matches any part of the value.")
			add("STRING", "json_or_timestamp|[time_zone]", "Converts a JSON string or formats a timestamp as SQL text. The optional time zone applies to timestamps.")
			add("SAFE_CAST", "expression|type", "Converts a value, returning NULL for runtime conversion errors.")
			safe := functions["SAFE_CAST"]
			safe.separator = " AS "
			functions["SAFE_CAST"] = safe
			addBigQuerySignatures(func(name, params, description string) {
				if _, exists := functions[name]; exists {
					return
				}
				var list []string
				if params != "" {
					list = strings.Split(params, "\t")
				}
				functions[name] = sqlFunctionSignature{name: name, params: list, description: description}
			})
			// Position specifiers are documented under array subscript operators.
			for name, description := range map[string]string{
				"OFFSET":       "Uses a zero-based array index. An out-of-range index raises an error.",
				"ORDINAL":      "Uses a one-based array index. An out-of-range index raises an error.",
				"SAFE_OFFSET":  "Uses a zero-based array index. An out-of-range index returns NULL.",
				"SAFE_ORDINAL": "Uses a one-based array index. An out-of-range index returns NULL.",
			} {
				functions[name] = sqlFunctionSignature{name: name, params: []string{"index"}, description: description, subscript: true}
			}
		}
		if dialect == sqlDialectSparkSQL {
			addSparkSQLSignatures(add, functions)
		}
		for name, signature := range functions {
			if len(signature.params) > 0 && (signature.params[len(signature.params)-1] == "..." || signature.params[len(signature.params)-1] == "[...]") {
				signature.variadic = true
				functions[name] = signature
			}
		}
		catalog[dialect] = functions
	}
	return catalog
}()

type sqlSignatureHelp struct {
	signature sqlFunctionSignature
	argument  int
	parameter int
}

func startsArraySubscript(tokens []completionToken) bool {
	return len(tokens) > 0 && tokens[len(tokens)-1].text == "["
}

// functionNameAt returns the name ending at index, including a GoogleSQL
// built-in namespace when the reference has exactly two unquoted components.
func functionNameAt(tokens []completionToken, index int, dialect sqlDialect) (string, int) {
	if index < 0 || !tokens[index].identifier || tokens[index].quoted {
		return "", index
	}
	name := strings.ToUpper(tokens[index].text)
	if index < 2 || tokens[index-1].text != "." {
		return name, index
	}
	if dialect != sqlDialectBigQuery || !tokens[index-2].identifier || tokens[index-2].quoted ||
		index >= 3 && tokens[index-3].text == "." {
		return "", index
	}
	return strings.ToUpper(tokens[index-2].text) + "." + name, index - 2
}

func functionArgumentHelp(sql string, offset int, engine database.Engine, adobe ...bool) *sqlSignatureHelp {
	if len(sql) > completionSQLLimit || offset < 0 || offset > len(sql) {
		return nil
	}
	isAdobe := len(adobe) > 0 && adobe[0]
	dialect := sqlDialectFor(engine, isAdobe)
	lo, _ := statementRange(sql, offset, engine)
	tokens, _ := completionTokens(sql[lo:offset], engine)
	if len(tokens) > 32768 {
		return nil
	}
	type call struct {
		name     string
		argument int
		bracket  string
	}
	var stack []call
	for i, t := range tokens {
		switch t.text {
		case "(", "[":
			name := ""
			if t.text == "(" {
				var start int
				name, start = functionNameAt(tokens, i-1, dialect)
				if signature := sqlFunctionCatalog[dialect][name]; signature.subscript && !startsArraySubscript(tokens[:start]) {
					name = ""
				}
			}
			stack = append(stack, call{name: name, bracket: t.text})
		case ")", "]":
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		default:
			if len(stack) == 0 {
				continue
			}
			current := &stack[len(stack)-1]
			if t.text == "," || t.keyword("AS") && (current.name == "CAST" || current.name == "SAFE_CAST" || current.name == "TRY_CAST") {
				current.argument++
			}
		}
	}
	for i := len(stack) - 1; i >= 0; i-- {
		if stack[i].name == "" {
			continue
		}
		signature, ok := sqlFunctionCatalog[dialect][stack[i].name]
		if !ok {
			return nil
		}
		argument := stack[i].argument
		if dialect == sqlDialectBigQuery && argument == 0 && len(signature.params) == 0 {
			return &sqlSignatureHelp{signature: signature, parameter: -1}
		}
		parameter := argument
		if signature.variadic {
			parameter = min(argument, len(signature.params)-1)
		}
		if parameter >= len(signature.params) {
			return nil
		}
		return &sqlSignatureHelp{signature: signature, argument: argument, parameter: parameter}
	}
	return nil
}

func (t *queryTab) functionHelp(engine database.Engine, adobe bool) *sqlSignatureHelp {
	sel := t.state.Selection()
	if sel.Anchor != sel.Head || t.signatureDismissed {
		return nil
	}
	dialect := sqlDialectFor(engine, adobe)
	version := t.state.Buffer.Version()
	if !t.signatureCached || version != t.signatureVersion || sel.Head != t.signatureOffset || dialect != t.signatureDialect {
		t.signatureCached = true
		t.signatureVersion, t.signatureOffset, t.signatureDialect = version, sel.Head, dialect
		t.signatureHelp = functionArgumentHelp(t.state.Buffer.String(), sel.Head, engine, adobe)
	}
	return t.signatureHelp
}

func functionHelpView(c *ui.Context, k palette, help *sqlSignatureHelp) {
	s := help.signature
	ui.Row(c.Key("sql-signature-help")).FillWidth().Height(27).Shrink(0).MinWidth(0).Padding(0, 10).Gap(5).AlignItems(ui.Center).Background(k.header).Clip().Label("SQL function arguments").Tooltip(s.label() + "\n" + s.description).Children(func() {
		ui.Text(c, s.name+"(").SingleLine().Font("JetBrains Mono").FontSize(11).TextColor(k.muted).Shrink(0)
		for i, param := range s.params {
			color := k.muted
			weight := 400
			if i == help.parameter {
				color = k.text
				weight = 600
			}
			ui.Text(c, param).SingleLine().Font("JetBrains Mono").FontSize(11).FontWeight(weight).TextColor(color).Shrink(0).Label(fmt.Sprintf("Function parameter %d", i+1))
			if i+1 < len(s.params) {
				sep := ","
				if s.separator != "" {
					sep = strings.TrimSpace(s.separator)
				}
				ui.Text(c, sep).FontSize(11).TextColor(k.muted).Shrink(0)
			}
		}
		ui.Text(c, ")").FontSize(11).TextColor(k.muted).Shrink(0)
		if help.parameter >= 0 {
			label := fmt.Sprintf("Argument %d", help.argument+1)
			if s.description != "" {
				label += " · " + s.description
			}
			ui.Text(c, label).SingleLine().MinWidth(0).FontSize(11).TextColor(k.muted)
		}
	})
}
