package tree_sitter_squirrel_test

import (
	"testing"

	tree_sitter "github.com/tree-sitter/go-tree-sitter"
	tree_sitter_squirrel "github.com/tree-sitter-grammars/tree-sitter-squirrel/bindings/go"
)

func TestCanLoadGrammar(t *testing.T) {
	language := tree_sitter.NewLanguage(tree_sitter_squirrel.Language())
	if language == nil {
		t.Errorf("Error loading Squirrel grammar")
	}
}
