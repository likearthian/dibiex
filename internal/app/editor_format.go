package app

import (
	"regexp"
	"strings"

	"dibiex/internal/database"
	"github.com/egoist/mygo/ui/editor"
)

var sqlClause = regexp.MustCompile(`(?i)^(?:SELECT|WITH|FROM|WHERE|(?:(?:LEFT|RIGHT|FULL)(?:\s+OUTER)?\s+|(?:INNER|CROSS|NATURAL)\s+)?JOIN|ON|GROUP\s+BY|HAVING|QUALIFY|ORDER\s+BY|LIMIT|VALUES|SET|RETURNING|INSERT\s+INTO|UPDATE|DELETE\s+FROM|MERGE\s+INTO)(?:[ \t]|$)`)
var sqlSetOperator = regexp.MustCompile(`(?i)^(?:UNION|INTERSECT|EXCEPT)(?:[ \t]|$)`)

func sqlIndentSettings(state *editor.State) (size int, tabs bool) {
	lang := state.Buffer.Language()
	tabs = state.Indent == editor.IndentTabs || state.Indent != editor.IndentSpaces && lang != nil && lang.HardTabs
	size = state.TabSize
	if size <= 0 && lang != nil {
		size = lang.TabSize
	}
	if size <= 0 {
		size = 4
	}
	return size, tabs
}

func sqlIndentUnit(state *editor.State) string {
	size, tabs := sqlIndentSettings(state)
	if tabs {
		return "\t"
	}
	return strings.Repeat(" ", size)
}

// sqlIndentEdits only changes indentation on existing lines. Tokens let it
// leave text inside multiline strings, quoted identifiers and comments alone.
func sqlIndentEdits(sql, unit string, engine database.Engine) []editor.Edit {
	if len(sql) > completionSQLLimit {
		return nil
	}
	tokens, _ := completionTokens(sql, engine)
	if len(tokens) > 32768 {
		return nil
	}
	type level struct {
		base  int
		body  bool
		close int
	}
	levels := []level{{}}
	var edits []editor.Edit
	offset, token := 0, 0
	for line := range strings.SplitSeq(sql, "\n") {
		end := offset + len(line)
		first := token
		for token < len(tokens) && tokens[token].start < end {
			token++
		}
		content := strings.TrimLeft(line, " \t")
		current := &levels[len(levels)-1]
		indent := current.base
		if current.body {
			indent++
		}
		if first < token && tokens[first].start == end-len(content) {
			switch {
			case tokens[first].text == ")" || tokens[first].text == "]":
				indent = current.close
			case sqlClause.MatchString(content):
				indent = current.base
				current.body = true
			case sqlSetOperator.MatchString(content):
				indent = current.base
				current.body = false
			}
			want := strings.Repeat(unit, indent)
			if leading := line[:len(line)-len(content)]; leading != want {
				edits = append(edits, editor.Edit{Start: offset, End: offset + len(leading), Text: want})
			}
		}
		for _, tok := range tokens[first:token] {
			if tok.quoted {
				continue
			}
			switch tok.text {
			case "(", "[":
				if len(levels) >= 128 {
					return nil
				}
				levels = append(levels, level{base: indent + 1, close: indent})
			case ")", "]":
				if len(levels) > 1 {
					levels = levels[:len(levels)-1]
				}
			case ";":
				if len(levels) == 1 {
					levels[0].body = false
				}
			}
		}
		offset = end + 1
	}
	return edits
}

func (a *App) formatSQL(tab *queryTab) {
	state := &tab.state
	if state.ReadOnly {
		return
	}
	buffer := state.Buffer
	snapshot := buffer.Snapshot()
	if snapshot.Len() > completionSQLLimit {
		a.status = "Format SQL supports drafts up to 256 KiB"
		return
	}
	if edits := sqlIndentEdits(snapshot.String(), sqlIndentUnit(state), a.client.Engine()); len(edits) > 0 {
		buffer.Edit(edits...)
	}
}
