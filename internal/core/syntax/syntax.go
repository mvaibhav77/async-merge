package syntax

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/bash"
	"github.com/smacker/go-tree-sitter/c"
	"github.com/smacker/go-tree-sitter/cpp"
	"github.com/smacker/go-tree-sitter/csharp"
	"github.com/smacker/go-tree-sitter/css"
	"github.com/smacker/go-tree-sitter/cue"
	"github.com/smacker/go-tree-sitter/dockerfile"
	"github.com/smacker/go-tree-sitter/elixir"
	"github.com/smacker/go-tree-sitter/elm"
	"github.com/smacker/go-tree-sitter/golang"
	"github.com/smacker/go-tree-sitter/groovy"
	"github.com/smacker/go-tree-sitter/hcl"
	"github.com/smacker/go-tree-sitter/html"
	"github.com/smacker/go-tree-sitter/java"
	"github.com/smacker/go-tree-sitter/javascript"
	"github.com/smacker/go-tree-sitter/kotlin"
	"github.com/smacker/go-tree-sitter/lua"
	"github.com/smacker/go-tree-sitter/ocaml"
	"github.com/smacker/go-tree-sitter/php"
	"github.com/smacker/go-tree-sitter/protobuf"
	"github.com/smacker/go-tree-sitter/python"
	"github.com/smacker/go-tree-sitter/ruby"
	"github.com/smacker/go-tree-sitter/rust"
	"github.com/smacker/go-tree-sitter/scala"
	"github.com/smacker/go-tree-sitter/sql"
	"github.com/smacker/go-tree-sitter/svelte"
	"github.com/smacker/go-tree-sitter/swift"
	"github.com/smacker/go-tree-sitter/toml"
	"github.com/smacker/go-tree-sitter/typescript/tsx"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

func getSitterLanguage(filename string) *sitter.Language {
	base := strings.ToLower(filepath.Base(filename))
	ext := strings.ToLower(filepath.Ext(filename))

	if base == "dockerfile" {
		return dockerfile.GetLanguage()
	}

	switch ext {
	case ".ts":
		return typescript.GetLanguage()
	case ".tsx":
		return tsx.GetLanguage()
	case ".js", ".jsx", ".mjs", ".cjs":
		return javascript.GetLanguage()
	case ".go":
		return golang.GetLanguage()
	case ".py":
		return python.GetLanguage()
	case ".java":
		return java.GetLanguage()
	case ".kt", ".kts":
		return kotlin.GetLanguage()
	case ".rb":
		return ruby.GetLanguage()
	case ".rs":
		return rust.GetLanguage()
	case ".swift":
		return swift.GetLanguage()
	case ".php", ".phtml":
		return php.GetLanguage()
	case ".scala", ".sc":
		return scala.GetLanguage()
	case ".groovy", ".gradle":
		return groovy.GetLanguage()
	case ".sql":
		return sql.GetLanguage()
	case ".proto":
		return protobuf.GetLanguage()
	case ".c":
		return c.GetLanguage()
	case ".h", ".cc", ".cpp", ".cxx", ".hpp", ".hh", ".hxx":
		return cpp.GetLanguage()
	case ".cs":
		return csharp.GetLanguage()
	case ".html", ".htm":
		return html.GetLanguage()
	case ".css":
		return css.GetLanguage()
	case ".svelte":
		return svelte.GetLanguage()
	case ".sh", ".bash", ".zsh":
		return bash.GetLanguage()
	case ".lua":
		return lua.GetLanguage()
	case ".toml":
		return toml.GetLanguage()
	case ".cue":
		return cue.GetLanguage()
	case ".ml", ".mli":
		return ocaml.GetLanguage()
	case ".hcl", ".tf", ".tfvars":
		return hcl.GetLanguage()
	case ".ex", ".exs":
		return elixir.GetLanguage()
	case ".elm":
		return elm.GetLanguage()
	default:
		return nil
	}
}

func GetSitterParser(filename string) *sitter.Parser {
	lang := getSitterLanguage(filename)
	if lang == nil {
		return nil
	}

	parser := sitter.NewParser()
	parser.SetLanguage(lang)
	return parser
}

func IsValidSyntax(code string, filename string) bool {
	ok, _ := ValidateSyntax(code, filename)
	return ok
}

// ValidateSyntax checks parse validity and returns a human-readable issue when invalid.
func ValidateSyntax(code string, filename string) (bool, string) {
	lang := getSitterLanguage(filename)
	if lang == nil {
		return true, ""
	}

	parser := sitter.NewParser()
	parser.SetLanguage(lang)

	tree, err := parser.ParseCtx(context.Background(), nil, []byte(code))
	if err != nil {
		return false, err.Error()
	}

	if !tree.RootNode().HasError() {
		return true, ""
	}

	if issue := firstSyntaxIssue(tree.RootNode(), []byte(code)); issue != "" {
		return false, issue
	}
	return false, "tree-sitter reported parse errors"
}

func firstSyntaxIssue(n *sitter.Node, source []byte) string {
	if n == nil {
		return ""
	}
	if n.IsMissing() || n.Type() == "ERROR" {
		line := int(n.StartPoint().Row) + 1
		snippet := n.Content(source)
		if len(snippet) > 80 {
			snippet = snippet[:80] + "..."
		}
		return fmt.Sprintf("line %d: %s node %q", line, n.Type(), strings.TrimSpace(snippet))
	}
	for i := 0; i < int(n.NamedChildCount()); i++ {
		if msg := firstSyntaxIssue(n.NamedChild(i), source); msg != "" {
			return msg
		}
	}
	for i := 0; i < int(n.ChildCount()); i++ {
		if msg := firstSyntaxIssue(n.Child(i), source); msg != "" {
			return msg
		}
	}
	return ""
}

// IsSupportedLanguage reports whether filename maps to a registered tree-sitter
// grammar (AST mapping + syntax validation). Unsupported files defer to Git.
func IsSupportedLanguage(filename string) bool {
	return getSitterLanguage(filename) != nil
}
