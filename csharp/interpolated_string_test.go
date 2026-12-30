package csharp_test

import (
	"context"
	"strings"
	"testing"
	"time"

	sitter "github.com/api-extraction-examples/go-tree-sitter"
	"github.com/api-extraction-examples/go-tree-sitter/csharp"
)

// interpolatedString returns an interpolated string literal as the grammar
// reads it: its text as written, and each hole's expression as <expression>.
func interpolatedString(t *testing.T, literal string) string {
	t.Helper()
	src := []byte("class C { string M() { return " + literal + "; } }\nclass Tail { }")
	assertCleanParse(t, string(src))
	root, err := sitter.ParseCtx(context.Background(), src, csharp.GetLanguage())
	if err != nil {
		t.Fatal(err)
	}
	var find func(n *sitter.Node) *sitter.Node
	find = func(n *sitter.Node) *sitter.Node {
		if n.Type() == "interpolated_string_expression" {
			return n
		}
		for i := 0; i < int(n.NamedChildCount()); i++ {
			if found := find(n.NamedChild(i)); found != nil {
				return found
			}
		}
		return nil
	}
	str := find(root)
	if str == nil || str.Content(src) != literal {
		t.Fatalf("%s is not one interpolated string: %s", literal, root.String())
	}
	var read strings.Builder
	for i := 0; i < int(str.NamedChildCount()); i++ {
		switch child := str.NamedChild(i); child.Type() {
		case "string_content", "escape_sequence":
			read.WriteString(child.Content(src))
		case "interpolation":
			read.WriteString("<" + child.NamedChild(1).Content(src) + ">")
		}
	}
	return read.String()
}

// `{{` and `}}` are escaped braces, so an odd run of opening braces ends in
// a hole (NV-4124, NV-4621, NV-8782), and a verbatim string's `""` is a
// quote wherever it stands (NV-5920). A raw string has no brace escape: a
// hole opens with as many braces as the string has `$`, the last ones of a
// longer run.
//
// Reference: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/tokens/interpolated
// Reference: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/tokens/raw-string
func TestCSharp_InterpolatedStringPieces(t *testing.T) {
	for _, tc := range []struct{ literal, want string }{
		{`$""`, ``},
		{`$"{x}"`, `<x>`},
		{`$"{{x}}"`, `{{x}}`},
		{`$"{{{x}}}"`, `{{<x>}}`},
		{`$"{{{{x}}}}"`, `{{{{x}}}}`},
		{`$"{{{{{x}}}}}"`, `{{{{<x>}}}}`},
		{`$"b/{{{nameof(id)}:guid}}"`, `b/{{<nameof(id)>:guid}}`},
		{`$"{{{ x}}}"`, `{{<x>}}`},
		{`$"{x}{{{y}"`, `<x>{{<y>`},
		{`$"{{{"x"}}}"`, `{{<"x">}}`},
		{`$"\"{x}\""`, `\"<x>\"`},
		{`$@""`, ``},
		{`$@"{{{x}}}"`, `{{<x>}}`},
		{`$@"{x}"""`, `<x>""`},
		{`$@"a=""{x}"""`, `a=""<x>""`},
		{`@$"a=""{x}"""`, `a=""<x>""`},
		{`$@"""{x}""{y}"`, `""<x>""<y>`},
		{`$@""""`, `""`},
		{`$"""{x} "q" {y}"""`, `<x> "q" <y>`},
		{`$$"""{x} {{y}}"""`, `{x} <y>`},
		{`$$"""{"a": {{{x}}}}"""`, `{"a": {<x>}}`},
		{`$"""{{{{"""`, `{{{{`},
	} {
		t.Run(tc.literal, func(t *testing.T) {
			if got := interpolatedString(t, tc.literal); got != tc.want {
				t.Errorf("read as %s, want %s", got, tc.want)
			}
		})
	}
}

// Statements of squidex, bitwarden, Dnn.Platform and Smartstore.
func TestCSharp_InterpolatedStringInStatements(t *testing.T) {
	for _, code := range []string{
		`class C { string M() { return $"{{{string.Join(",", entries)}}}"; } }`,
		`class C { string M() { return $"{{{string.Join(", ", this.Select(x => $"\"{x.Key}\":{x.Value.ToJsonString()}"))}}}"; } }`,
		`class C { E M() { return Error($""); } }`,
		`class C { bool M() { return s.Contains($@"package name=""{package.Name}""") && x; } }`,
		"class C { string M() { return $@\"\n{{\n  \"\"a\"\": \"\"{x}\"\"\n}}\"; } }",
	} {
		assertCleanParse(t, code)
	}
}

// A run of braces is read once, however long it is.
func TestCSharp_BraceRunIsLinear(t *testing.T) {
	for _, quote := range []string{`$"""`, `$$"""`, `$"`, `$@"`} {
		start := time.Now()
		assertCleanParse(t, "class C { string M() { return "+quote+strings.Repeat("{", 100000)+strings.TrimLeft(quote, "$@")+"; } }")
		if elapsed := time.Since(start); elapsed > 5*time.Second {
			t.Errorf("%s took %v", quote, elapsed)
		}
	}
}
