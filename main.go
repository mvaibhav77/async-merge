package main

import (
	"context"
	"fmt"
	"time"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

func main() {
	// 1. Initialize the Parser with standard TypeScript
	parser := sitter.NewParser()
	parser.SetLanguage(typescript.GetLanguage())

	// 2. Hardcoded test cases (Base, Local, Master)
	baseCode := []byte(`
function greet() {
  console.log("Hello");
}
`)

	localCode := []byte(`
function greet() {
  console.log("Hello, Local");
}
function newLocalAction() {
  return true;
}
`)

	masterCode := []byte(`
function greet() {
  console.log("Hello, Master");
}
function newMasterAction() {
  return false;
}
`)

	// 3. Track metrics for the breakthrough
	start := time.Now()

	// 4. Parse into ASTs
	ctx := context.Background()
	baseTree, _ := parser.ParseCtx(ctx, nil, baseCode)
	localTree, _ := parser.ParseCtx(ctx, nil, localCode)
	masterTree, _ := parser.ParseCtx(ctx, nil, masterCode)

	parseTime := time.Since(start)

	// 5. Basic Traversal: Print function declarations found in the root
	fmt.Printf("\n⏱️ AST Parsing completed in %v\n\n", parseTime)

	extractFunctionNames(baseTree.RootNode(), baseCode, "Base")
	extractFunctionNames(localTree.RootNode(), localCode, "Local")
	extractFunctionNames(masterTree.RootNode(), masterCode, "Master")
}

// extractFunctionNames traverses the root and prints the names of defined functions
func extractFunctionNames(node *sitter.Node, sourceCode []byte, label string) {
	var functions []string

	// Iterate through the direct children of the root node
	for i := 0; i < int(node.NamedChildCount()); i++ {
		child := node.NamedChild(i)
		
		if child.Type() == "function_declaration" {
			// In Tree-sitter's TS grammar, the function name is a field
			nameNode := child.ChildByFieldName("name")
			if nameNode != nil {
				functions = append(functions, nameNode.Content(sourceCode))
			}
		}
	}

	fmt.Printf("[%s] Functions found: %v\n", label, functions)
}