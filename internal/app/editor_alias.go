package app

import (
	"strings"
	"unicode/utf8"
)

type sqlAlias struct {
	name       completionToken
	start, end int
	kind       string
}

func (s *inferredScope) projectedAlias(token completionToken, declarationOnly bool) (sqlAlias, bool) {
	var found sqlAlias
	for expr := range s.projections {
		alias, input := projectionAlias(expr)
		if !alias.identifier || s.inference.name(alias.text) != s.inference.name(token.text) {
			continue
		}
		info := sqlAlias{name: alias, start: input[0].start, end: input[len(input)-1].end, kind: "SELECT alias"}
		if alias.start == token.start {
			return info, true
		}
		if declarationOnly {
			continue
		}
		if found.name.identifier {
			return sqlAlias{}, false
		}
		found = info
	}
	return found, found.name.identifier
}

func (source *inferredSource) queryAlias(token completionToken) (sqlAlias, bool) {
	for depth := 0; source != nil && len(source.names) == 0 && depth < inferenceDepthLimit; depth++ {
		if source.query != nil {
			return source.query.projectedAlias(token, false)
		}
		source = source.binding
	}
	return sqlAlias{}, false
}

func (s *inferredScope) namedSource(name string) *inferredSource {
	for current := s; current != nil; current = current.parent {
		var found *inferredSource
		for _, source := range current.sources {
			if s.inference.name(source.name) == s.inference.name(name) {
				if found != nil {
					return nil
				}
				found = source
			}
		}
		if found != nil {
			return found
		}
	}
	return nil
}

func (s *inferredScope) aliasAt(tokens []completionToken, index int) (sqlAlias, bool) {
	token := tokens[index]
	if s == nil || index+1 < len(tokens) && tokens[index+1].text == "(" {
		return sqlAlias{}, false
	}
	if index > 0 && tokens[index-1].text == "." {
		if index > 1 && tokens[index-2].identifier && (index < 3 || tokens[index-3].text != ".") {
			return s.namedSource(tokens[index-2].text).queryAlias(token)
		}
		return sqlAlias{}, false
	}
	qualifier := index+1 < len(tokens) && tokens[index+1].text == "."
	if !qualifier {
		if alias, ok := s.projectedAlias(token, !s.outputAliasesVisible(token.start)); ok {
			return alias, true
		}
	}
	if source := s.namedSource(token.text); source != nil && source.definition.identifier && source.referenceEnd > source.referenceStart &&
		(len(source.path) == 0 || token.start < source.referenceStart || token.start >= source.referenceEnd) {
		return sqlAlias{name: source.definition, start: source.referenceStart, end: source.referenceEnd, kind: "Relation alias"}, true
	}
	if !qualifier && len(s.sources) == 1 && !s.tableContext(token.start) {
		return s.sources[0].queryAlias(token)
	}
	return sqlAlias{}, false
}

func (alias sqlAlias) preview(sql string) string {
	text := strings.TrimSpace(sql[alias.start:alias.end])
	for i, offset := 0, 0; offset < len(text); i++ {
		if i == 160 {
			return strings.TrimSpace(text[:offset]) + "…"
		}
		_, size := utf8.DecodeRuneInString(text[offset:])
		offset += size
	}
	return text
}
