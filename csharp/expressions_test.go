package csharp_test

import (
	"strings"
	"testing"
)

type shapeCase struct{ code, want string }

func assertShapes(t *testing.T, cases []shapeCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.code, func(t *testing.T) {
			ast := assertCleanParse(t, "class C { unsafe void M() { "+tc.code+" } }")
			if !strings.Contains(ast, tc.want) {
				t.Errorf("want %q in %s", tc.want, ast)
			}
		})
	}
}

// async is a contextual keyword: a modifier before a lambda, an anonymous
// method or a method, and an ordinary name elsewhere (NV-5066).
//
// Reference: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/keywords/#contextual-keywords
func TestCSharp_AsyncAsIdentifier(t *testing.T) {
	assertShapes(t, []shapeCase{
		{`if (async) { }`, `(if_statement condition: (identifier) `},
		{`while (async) { }`, `(while_statement condition: (identifier) `},
		{`var x = async;`, `(variable_declarator name: (identifier) (identifier))`},
		{`async = true;`, `(assignment_expression left: (identifier) `},
		{`var x = async ? 1 : 2;`, `(conditional_expression condition: (identifier) `},
		{`var x = async ? ["x"] : ["y"];`, `(conditional_expression condition: (identifier) consequence: (collection_expression `},
		{`var x = !async;`, `(prefix_unary_expression (identifier))`},
		{`var x = async && B;`, `(binary_expression left: (identifier) right: (identifier))`},
		{`var x = async.ToString();`, `(member_access_expression expression: (identifier) `},
		{`return async;`, `(return_statement (identifier))`},
		{`N(async);`, `(invocation_expression function: (identifier) arguments: (argument_list (argument (identifier))))`},
		{`N(x, async);`, `(argument_list (argument (identifier)) (argument (identifier)))`},
		{`N(flag: async);`, `(argument name: (identifier) (identifier))`},
		{`N(async: async);`, `(argument name: (identifier) (identifier))`},
		// The modifier.
		{`F(async () => await G());`, `(lambda_expression (modifier) parameters: `},
		{`F(async y => await G(y));`, `(lambda_expression (modifier) parameters: `},
		{`F(async, async (y, z) => { });`, `(argument (identifier)) (argument (lambda_expression (modifier) `},
		{`F(async delegate { });`, `(anonymous_method_expression (modifier) `},
		{`F(async Task<int> (int y) => y);`, `(lambda_expression (modifier) type: `},
		{`async Task L() { }`, `(local_function_statement (modifier) `},
	})
}

// with, partial and required are names outside the constructs they belong to.
func TestCSharp_ContextualKeywordsAsIdentifiers(t *testing.T) {
	assertShapes(t, []shapeCase{
		{`required = false;`, `(assignment_expression left: (identifier) `},
		{`partial = await F();`, `(assignment_expression left: (identifier) `},
		{`var with = p with { X = 1 };`, `(variable_declarator name: (identifier) (with_expression (identifier) `},
	})
	for code, want := range map[string]string{
		`class C { public required string Name { get; set; } }`: `(property_declaration (modifier) (modifier) `,
		`public partial class C { partial void M(); }`:          `(method_declaration (modifier) `,
		`class C { public partial C(int x); }`:                  `(constructor_declaration (modifier) (modifier) `,
	} {
		if ast := assertCleanParse(t, code); !strings.Contains(ast, want) {
			t.Errorf("want %q in %s", want, ast)
		}
	}
}

// A method that returns by reference can be assigned to (NV-5064).
//
// Reference: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/statements/jump-statements#ref-returns
func TestCSharp_AssignToRefReturningCall(t *testing.T) {
	const assigned = `(assignment_expression left: (invocation_expression `
	assertShapes(t, []shapeCase{
		{`GetRef() = 1;`, assigned},
		{`o.GetRef() = 1;`, assigned},
		{`Unsafe.As<byte, ulong>(ref span[0]) = 1;`, assigned},
		{`Unsafe.Add(ref root, offset++) = value;`, assigned},
		{`CollectionsMarshal.GetValueRefOrAddDefault(d, k, out _) += v;`, assigned},
		{`GetRef()++;`, `(postfix_unary_expression (invocation_expression `},
		{`M(x);`, `(expression_statement (invocation_expression `},
	})
}

// Prefix * and & bind looser than member access, element access and
// invocation (NV-5065).
//
// Reference: https://learn.microsoft.com/en-us/dotnet/csharp/language-reference/operators/pointer-related-operators#operator-precedence
func TestCSharp_PointerOperandIsPrimaryExpression(t *testing.T) {
	const (
		ofMember  = `(prefix_unary_expression (member_access_expression `
		ofElement = `(prefix_unary_expression (element_access_expression `
		ofCall    = `(prefix_unary_expression (invocation_expression `
		target    = `(assignment_expression left: `
	)
	assertShapes(t, []shapeCase{
		{`var x = *slice.ptr;`, ofMember},
		{`var x = *a[i];`, ofElement},
		{`var x = *Get();`, ofCall},
		{`N(*Get());`, ofCall},
		{`*o.Field = 1;`, target + ofMember},
		{`*p->q = 1;`, target + ofMember},
		{`*a[0] = 1;`, target + ofElement},
		{`*Get() = 1;`, target + ofCall},
		{`*this.Get() = 1;`, target + ofCall},
		{`*Get<int>() += 1;`, target + ofCall},
		{`*o.Span.ToPointer() = 1;`, target + ofCall},
		{`*(long*)this.ToPointer() = e;`, target + `(prefix_unary_expression (cast_expression type: (pointer_type type: (predefined_type)) value: (invocation_expression `},
		{`*(int*)&holder = 1;`, target + `(prefix_unary_expression (cast_expression `},
		{`(*p).q = 1;`, target + `(member_access_expression expression: (parenthesized_expression `},
		{`var x = &a[0];`, ofElement},
		{`var x = &a.b;`, ofMember},
		{`var x = &Get(ref y);`, ofCall},
		{`*((S*)p)->q = 1;`, target + ofMember},
		{`fixed (T* p = &a![0]) { }`, ofElement},
		{`fixed (T* p = &a!.b) { }`, ofMember},
		{`var x = *(int*)new P(p).Q();`, `(prefix_unary_expression (cast_expression type: (pointer_type type: (predefined_type)) value: (invocation_expression function: (member_access_expression expression: (object_creation_expression `},
		{`var x = *(int*)(void*)new P(p).Q();`, `(prefix_unary_expression (cast_expression type: (pointer_type type: (predefined_type)) value: (cast_expression type: (pointer_type type: (predefined_type)) value: (invocation_expression function: (member_access_expression expression: (object_creation_expression `},
		{`*(int*)new IntPtr(a).ToPointer() = 1;`, target + `(prefix_unary_expression (cast_expression type: (pointer_type type: (predefined_type)) value: (invocation_expression function: (member_access_expression expression: (object_creation_expression `},
		{`var x = *(int*)typeof(T).TypeHandle.Value;`, `(prefix_unary_expression (cast_expression type: (pointer_type type: (predefined_type)) value: (member_access_expression expression: (member_access_expression expression: (typeof_expression `},
		{`var x = *new P(p).Q;`, ofMember + `expression: (object_creation_expression `},
		{`var x = *(int*)new P(p)[0];`, `(prefix_unary_expression (cast_expression type: (pointer_type type: (predefined_type)) value: (element_access_expression expression: (object_creation_expression `},
		{`var x = *(byte*)__refvalue(tr, int*);`, `(prefix_unary_expression (cast_expression type: (pointer_type type: (predefined_type)) value: (refvalue_expression `},
		{`var x = *__refvalue(t, S).p;`, ofMember + `expression: (refvalue_expression `},
		{`var x = *(int*)((delegate* unmanaged<int, int*>)p)(c);`, `(prefix_unary_expression (cast_expression type: (pointer_type type: (predefined_type)) value: (invocation_expression function: (parenthesized_expression (cast_expression type: (function_pointer_type `},
		{`var x = *((F)p)(c);`, ofCall + `function: (parenthesized_expression (cast_expression type: (identifier) value: (identifier))) `},
		{`((delegate* unmanaged<int, void>)(lpVtbl[3]))(this);`, `(expression_statement (invocation_expression function: (parenthesized_expression (cast_expression type: (function_pointer_type `},
	})
}

// A call in a pattern is a constant pattern, not a recursive one.
func TestCSharp_CallInPattern(t *testing.T) {
	assertShapes(t, []shapeCase{
		{`var x = y is P(1, 2);`, `(is_pattern_expression expression: (identifier) pattern: (constant_pattern (invocation_expression `},
	})
}

// The operators that are both binary and prefix are binary after an operand,
// a name in parentheses included.
func TestCSharp_ProductIsNotADereference(t *testing.T) {
	assertShapes(t, []shapeCase{
		{`var x = a * b.c;`, `(binary_expression left: (identifier) right: (member_access_expression `},
		{`var x = (a) * b;`, `(binary_expression left: (parenthesized_expression (identifier)) right: (identifier))`},
		{`var x = (a) * (b + c);`, `(binary_expression left: (parenthesized_expression (identifier)) right: (parenthesized_expression `},
		{`var x = (a) * -b;`, `(binary_expression left: (parenthesized_expression (identifier)) right: (prefix_unary_expression `},
		{`var x = (a) & b;`, `(binary_expression left: (parenthesized_expression (identifier)) right: (identifier))`},
		{`var x = (a) * (int)b;`, `(binary_expression left: (parenthesized_expression (identifier)) right: (cast_expression `},
		{`var x = (int)*p;`, `(cast_expression type: (predefined_type) value: (prefix_unary_expression (identifier)))`},
		{`T* p = q;`, `(variable_declaration type: (pointer_type type: (identifier)) `},
	})
}

// An argument declares a variable only after out, so a product is a product.
func TestCSharp_ArgumentIsNotADeclaration(t *testing.T) {
	assertShapes(t, []shapeCase{
		{`Skip(pageIndex * pageSize);`, `(argument (binary_expression `},
		{`F(a.b * c, d);`, `(argument (binary_expression `},
		{`F(out T* p);`, `(argument (declaration_expression type: (pointer_type `},
		{`F(out var p);`, `(argument (declaration_expression type: (implicit_type) `},
		{`F(out List<int> p);`, `(argument (declaration_expression type: (generic_name `},
		{`(A<B> a, C b) = t;`, `(argument (declaration_expression type: (generic_name `},
	})
}

// A name with type arguments is not a pair of comparisons.
func TestCSharp_GenericNameIsNotAComparison(t *testing.T) {
	assertShapes(t, []shapeCase{
		{`var x = (T)o.Get<A>(b);`, `(cast_expression type: (identifier) value: (invocation_expression `},
		{`var x = new List<A>(b) { c };`, `(object_creation_expression type: (generic_name `},
		{`var x = new M { Items = o.Map<A, B>(c), N = 1 };`, `right: (invocation_expression function: (member_access_expression expression: (identifier) name: (generic_name `},
		{`foreach (E<A> x in y) { }`, `(foreach_statement type: (generic_name `},
		{`if (a < b && c > d) { }`, `(binary_expression left: (binary_expression left: (identifier) right: (identifier)) right: (binary_expression `},
		{`var x = a < b;`, `(binary_expression left: (identifier) right: (identifier))`},
		{`switch (x) { case nameof(A): break; }`, `(constant_pattern (invocation_expression `},
	})
}
