package parser

import (
	"reflect"
	"testing"

	sitter "github.com/smacker/go-tree-sitter"
	"github.com/smacker/go-tree-sitter/typescript/typescript"
)

func TestMapCleanFile(t *testing.T) {
	// Initialize the TypeScript parser
	tsParser := sitter.NewParser()
	tsParser.SetLanguage(typescript.GetLanguage())

	// Mock TypeScript clean code based on your whiteboard example
	// Line 0 is the import.
	mockCode := `import { Stuff } from 'stuff';

class ClassA {
  public methodA() {
    const block = true;
    if (block) { return; }
  }

  private methodB() {
    for(let i=0; i<10; i++) {}
  }
}

function helperFunc() {
  return null;
}`

	// Convert to bytes for tree-sitter
	sourceBytes := []byte(mockCode)

	// Call our new Brain function
	blocks, err := MapCleanFile(tsParser, sourceBytes)
	if err != nil {
		t.Fatalf("MapCleanFile returned an error: %v", err)
	}

	// print the blocks for debugging
	for _, block := range blocks {
		t.Logf("Found block: %+v", block)
	}

	// Define exactly what we expect to extract
	// Note: Tree-sitter uses 0-indexed line numbers
	expectedBlocks := []CodeBlock{
		{Type: "class_declaration", Name: "ClassA", StartLine: 2, EndLine: 11},
		{Type: "method_definition", Name: "methodA", ParentName: "ClassA", StartLine: 3, EndLine: 6},
		{Type: "method_definition", Name: "methodB", ParentName: "ClassA", StartLine: 8, EndLine: 10},
		{Type: "function_declaration", Name: "helperFunc", StartLine: 13, EndLine: 15},
	}

	// Verify we got the correct number of blocks
	if len(blocks) != len(expectedBlocks) {
		t.Fatalf("expected %d blocks, got %d. \nBlocks found: %+v", len(expectedBlocks), len(blocks), blocks)
	}

	// Verify each bounding box matches our expectations exactly
	for i, expected := range expectedBlocks {
		actual := blocks[i]
		if !reflect.DeepEqual(actual, expected) {
			t.Errorf("Block %d mismatch.\nExpected: %+v\nActual:   %+v", i, expected, actual)
		}
	}
}