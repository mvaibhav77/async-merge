package parser

import (
	"context"

	sitter "github.com/smacker/go-tree-sitter"
)

// CodeBlock represents the clean, exact boundaries of a function or class.
type CodeBlock struct {
	Type       string // e.g., "class", "method", "function"
	Name       string // e.g., "processOrder"
	ParentName string // enclosing class/struct/interface, if any
	StartLine  int    // 0-indexed starting line
	EndLine    int    // 0-indexed ending line
}

// MapCleanFile reads a valid, conflict-free AST and returns the exact bounding boxes of its structures.
func MapCleanFile(parser *sitter.Parser, sourceCode []byte) ([]CodeBlock, error) {
	tree, err := parser.ParseCtx(context.Background(), nil, sourceCode)
	if err != nil {
		return nil, err
	}

	var blocks []CodeBlock
	root := tree.RootNode()

	var walk func(*sitter.Node, string)
	walk = func(n *sitter.Node, parentName string) {
		if n == nil {
			return
		}

		nodeType := n.Type()
		currentParent := parentName
		if isContainerNode(nodeType) {
			name := getNodeName(n, sourceCode)
			if name != "" && name != "anonymous" {
				currentParent = name
			}
		}

		if isStructuralNode(nodeType) {
			blocks = append(blocks, CodeBlock{
				Type:       nodeType,
				Name:       getNodeName(n, sourceCode),
				ParentName: parentName,
				StartLine:  int(n.StartPoint().Row),
				EndLine:    int(n.EndPoint().Row),
			})
		}

		for i := 0; i < int(n.NamedChildCount()); i++ {
			walk(n.NamedChild(i), currentParent)
		}
	}

	walk(root, "")
	return blocks, nil
}

func isContainerNode(nodeType string) bool {
	switch nodeType {
	case "class_declaration", "class_definition", "struct_declaration", "struct_item", "interface_declaration":
		return true
	default:
		return false
	}
}

// isStructuralNode determines if the node represents a boundary we care about.
func isStructuralNode(nodeType string) bool {
	switch nodeType {
	case "function_declaration", "function_definition", "function_item", "method_declaration", "method_definition":
		return true
	case "class_declaration", "class_definition", "struct_declaration", "struct_item", "interface_declaration":
		return true
	default:
		return false
	}
}

// getNodeName extracts the identifier name from the AST node.
func getNodeName(node *sitter.Node, sourceCode []byte) string {
	nameNode := node.ChildByFieldName("name")
	if nameNode != nil {
		return nameNode.Content(sourceCode)
	}
	return "anonymous"
}
