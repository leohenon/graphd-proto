package indexer

import (
	"context"
	"fmt"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
)

type ParseResult struct {
	Symbols []Symbol
	Imports []string
}

type Symbol struct {
	Name string
	Kind string
	Line uint32
}

func Parse(ctx context.Context, source []byte, language string) (*ParseResult, error) {
	cfg, ok := languages[language]
	if !ok {
		return nil, fmt.Errorf("unsupported language: %s", language)
	}

	parser := sitter.NewParser()
	parser.SetLanguage(cfg.language)

	tree, err := parser.ParseCtx(ctx, nil, source)
	if err != nil {
		return nil, fmt.Errorf("parse: %w", err)
	}
	defer tree.Close()

	result := &ParseResult{}

	if cfg.symbolQuery != "" {
		symbols, err := runQuery(cfg.language, cfg.symbolQuery, tree.RootNode(), source)
		if err == nil {
			for _, m := range symbols {
				if m.captureName == "name" {
					result.Symbols = append(result.Symbols, Symbol{
						Name: m.text,
						Kind: inferKind(m.nodeType),
						Line: m.line,
					})
				}
			}
		}
	}

	if cfg.importQuery != "" {
		imports, err := runQuery(cfg.language, cfg.importQuery, tree.RootNode(), source)
		if err == nil {
			for _, m := range imports {
				if m.captureName == "source" {
					src := strings.Trim(m.text, "\"'`")
					result.Imports = append(result.Imports, src)
				}
			}
		}
	}

	return result, nil
}

type queryMatch struct {
	text        string
	captureName string
	nodeType    string
	line        uint32
}

func runQuery(lang *sitter.Language, pattern string, node *sitter.Node, source []byte) ([]queryMatch, error) {
	q, err := sitter.NewQuery([]byte(pattern), lang)
	if err != nil {
		return nil, err
	}
	defer q.Close()

	cursor := sitter.NewQueryCursor()
	defer cursor.Close()
	cursor.Exec(q, node)

	var matches []queryMatch
	for {
		m, ok := cursor.NextMatch()
		if !ok {
			break
		}
		for _, c := range m.Captures {
			matches = append(matches, queryMatch{
				text:        c.Node.Content(source),
				captureName: q.CaptureNameForId(c.Index),
				nodeType:    c.Node.Type(),
				line:        c.Node.StartPoint().Row,
			})
		}
	}
	return matches, nil
}

func inferKind(nodeType string) string {
	switch {
	case strings.Contains(nodeType, "function"),
		strings.Contains(nodeType, "method"):
		return "function"
	case strings.Contains(nodeType, "class"):
		return "class"
	case strings.Contains(nodeType, "interface"):
		return "interface"
	case strings.Contains(nodeType, "type"),
		strings.Contains(nodeType, "struct"),
		strings.Contains(nodeType, "enum"):
		return "type"
	case strings.Contains(nodeType, "trait"):
		return "trait"
	default:
		return "variable"
	}
}
