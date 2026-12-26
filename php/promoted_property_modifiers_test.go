package php_test

import (
	"context"
	"strings"
	"testing"

	sitter "github.com/api-extraction-examples/go-tree-sitter"
	"github.com/api-extraction-examples/go-tree-sitter/php"
)

func parsePHP(t *testing.T, src string) string {
	t.Helper()
	n, err := sitter.ParseCtx(context.Background(), []byte(src), php.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	if n.HasError() {
		t.Errorf("unexpected parse error\nsrc: %s\ntree: %s", src, n.String())
	}
	return n.String()
}

// A promoted constructor parameter takes its modifiers in any order: two
// visibilities (PHP 8.4), readonly, and final (PHP 8.5). Any of them alone
// promotes the parameter (NV-4131).
//
// Reference: https://wiki.php.net/rfc/asymmetric-visibility-v2
// Reference: https://wiki.php.net/rfc/final_promotion
func TestPromotedPropertyModifiers_NV4131(t *testing.T) {
	for _, tc := range []struct{ modifiers, want string }{
		{`public`, `visibility: (visibility_modifier) type:`},
		{`public private(set)`, `visibility: (visibility_modifier) visibility: (visibility_modifier (operation)) type:`},
		{`protected(set) public readonly`, `visibility: (visibility_modifier (operation)) visibility: (visibility_modifier) readonly: (readonly_modifier) type:`},
		{`private(set)`, `visibility: (visibility_modifier (operation)) type:`},
		{`public readonly`, `visibility: (visibility_modifier) readonly: (readonly_modifier) type:`},
		{`readonly public`, `readonly: (readonly_modifier) visibility: (visibility_modifier) type:`},
		{`readonly`, `readonly: (readonly_modifier) type:`},
		{`final public`, `final: (final_modifier) visibility: (visibility_modifier) type:`},
		{`final`, `final: (final_modifier) type:`},
	} {
		t.Run(tc.modifiers, func(t *testing.T) {
			tree := parsePHP(t, `<?php class A { function __construct(`+tc.modifiers+` string $name = 'a', int $b) {} }`)
			if want := `(property_promotion_parameter ` + tc.want; !strings.Contains(tree, want) {
				t.Errorf("want %s in %s", want, tree)
			}
			if !strings.Contains(tree, `(simple_parameter type: (primitive_type)`) {
				t.Errorf("the plain parameter changed: %s", tree)
			}
		})
	}
}

// PHP 8.5 adds the (void) cast, which discards the result of a call
// (NV-4137).
//
// Reference: https://wiki.php.net/rfc/marking_return_value_as_important
func TestVoidCast_NV4137(t *testing.T) {
	for _, src := range []string{`<?php (void) f();`, `<?php (VOID)$a->b();`} {
		if tree := parsePHP(t, src); !strings.Contains(tree, `(expression_statement (cast_expression type: (cast_type) value: `) {
			t.Errorf("%s is no cast: %s", src, tree)
		}
	}
	if tree := parsePHP(t, `<?php function f(): void {}`); strings.Contains(tree, "cast_type") {
		t.Errorf("a return type became a cast: %s", tree)
	}
}

// Type names and `namespace` are names of class constants, as every keyword
// but `class` is.
//
// Reference: https://www.php.net/manual/en/reserved.php
func TestKeywordClassConstantNames(t *testing.T) {
	for _, name := range []string{"NAMESPACE", "MIXED", "VOID", "CALLABLE", "ITERABLE", "STRING", "INT", "NULL", "ARRAY", "NAME"} {
		for _, prefix := range []string{"const ", "public const string "} {
			tree := parsePHP(t, `<?php class A { `+prefix+name+` = 'x'; }`)
			if !strings.Contains(tree, "(const_element (name) ") {
				t.Errorf("%s%s: %s", prefix, name, tree)
			}
		}
	}
}
