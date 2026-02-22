package indexer

import (
	"path/filepath"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

type langConfig struct {
	name        string
	language    *sitter.Language
	symbolQuery string
	importQuery string
}

var languages = map[string]*langConfig{}

func init() {
	register("typescript", typescript.GetLanguage(), []string{".ts", ".tsx"},
		`[
			(function_declaration name: (identifier) @name)
			(class_declaration name: (type_identifier) @name)
			(interface_declaration name: (type_identifier) @name)
			(type_alias_declaration name: (type_identifier) @name)
			(enum_declaration name: (identifier) @name)
			(lexical_declaration (variable_declarator name: (identifier) @name))
		] @def`,
		`(import_statement source: (string) @source)`,
	)

	register("javascript", javascript.GetLanguage(), []string{".js", ".jsx", ".mjs", ".cjs"},
		`[
			(function_declaration name: (identifier) @name)
			(class_declaration name: (identifier) @name)
			(lexical_declaration (variable_declarator name: (identifier) @name))
			(variable_declaration (variable_declarator name: (identifier) @name))
		] @def`,
		`(import_statement source: (string) @source)`,
	)

	register("go", golang.GetLanguage(), []string{".go"},
		`[
			(function_declaration name: (identifier) @name)
			(method_declaration name: (field_identifier) @name)
			(type_declaration (type_spec name: (type_identifier) @name))
		] @def`,
		`(import_spec path: (interpreted_string_literal) @source)`,
	)

	register("python", python.GetLanguage(), []string{".py"},
		`[
			(function_definition name: (identifier) @name)
			(class_definition name: (identifier) @name)
		] @def`,
		`[
			(import_statement name: (dotted_name) @source)
			(import_from_statement module_name: (dotted_name) @source)
		]`,
	)

	register("rust", rust.GetLanguage(), []string{".rs"},
		`[
			(function_item name: (identifier) @name)
			(struct_item name: (type_identifier) @name)
			(enum_item name: (type_identifier) @name)
			(trait_item name: (type_identifier) @name)
			(impl_item type: (type_identifier) @name)
			(type_item name: (type_identifier) @name)
		] @def`,
		`(use_declaration argument: (_) @source)`,
	)
}

var extensionMap = map[string]string{}

func register(name string, lang *sitter.Language, exts []string, symbolQuery, importQuery string) {
	languages[name] = &langConfig{
		name:        name,
		language:    lang,
		symbolQuery: symbolQuery,
		importQuery: importQuery,
	}
	for _, ext := range exts {
		extensionMap[ext] = name
	}
}

func LanguageForFile(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	return extensionMap[ext]
}
