package golang_test

import (
	"context"
	"strings"
	"testing"

	sitter "github.com/api-extraction-examples/go-tree-sitter"
	"github.com/api-extraction-examples/go-tree-sitter/golang"
)

// Go 1.26 lets the operand of the built-in new be an expression, the initial
// value of the new variable (NV-6109). An operand that can be read as a type
// still is.
//
// Reference: https://go.dev/ref/spec#Allocation
func TestNewWithExpression_NV6109(t *testing.T) {
	cases := []struct{ operand, want string }{
		// Types, as before.
		{`T`, `(type_identifier)`},
		{`int`, `(type_identifier)`},
		{`pkg.T`, `(qualified_type `},
		{`[]int`, `(slice_type `},
		{`*T`, `(pointer_type `},
		{`map[string]int`, `(map_type `},
		{`struct{ A int }`, `(struct_type `},
		{`func(int) error`, `(function_type `},
		{`List[int]`, `(generic_type `},
		// Expressions.
		{`strings.TrimSpace(s)`, `(call_expression `},
		{`"base64"`, `(interpreted_string_literal`},
		{`1.5`, `(float_literal)`},
		{`true`, `(true)`},
		{`nil`, `(nil)`},
		{`n + 1`, `(binary_expression `},
		{`-1`, `(unary_expression `},
		{`x.y.z`, `(selector_expression `},
		{`x[1]`, `(index_expression `},
		{`T{A: 1}`, `(composite_literal `},
		{`&T{A: 1}`, `(unary_expression `},
		{`[]string{"a"}`, `(composite_literal `},
		{`[]byte("x")`, `(type_conversion_expression `},
		{`func(err error) { log(err) }`, `(func_literal `},
	}
	for _, tc := range cases {
		t.Run(tc.operand, func(t *testing.T) {
			src := "package p\n\nfunc f() {\n\tg(new(" + tc.operand + "))\n}\n"
			n, err := sitter.ParseCtx(context.Background(), []byte(src), golang.GetLanguage())
			if err != nil {
				t.Fatal(err)
			}
			tree := n.String()
			if n.HasError() {
				t.Fatalf("unexpected parse error: %s", tree)
			}
			if want := `function: (identifier) arguments: (argument_list ` + tc.want; !strings.Contains(tree, want) {
				t.Errorf("want the operand %s in %s", tc.want, tree)
			}
		})
	}
}

// make still takes a type first.
func TestMakeKeepsTypeOperand(t *testing.T) {
	src := "package p\n\nvar a, b = make([]int, n+1), make(T, 4)\n"
	n, err := sitter.ParseCtx(context.Background(), []byte(src), golang.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	tree := n.String()
	if n.HasError() || !strings.Contains(tree, "(argument_list (slice_type ") || !strings.Contains(tree, "(argument_list (type_identifier) (int_literal))") {
		t.Errorf("unexpected tree: %s", tree)
	}
}
