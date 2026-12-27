package npmgraph

import (
	"reflect"
	"strings"
	"testing"
)

func TestBraceBound(t *testing.T) {
	n := 2
	if got := braceBound(&n, 10); got != 2 {
		t.Fatal(got)
	}
	if got := braceBound(nil, 10); got != 10 {
		t.Fatal(got)
	}
	zero := 0
	if got := braceBound(&zero, 10); got != 0 {
		t.Fatal(got)
	}
}

func TestParseCommaParts(t *testing.T) {
	budget := &braceBudget{remaining: 100}
	if got, want := parseCommaParts("a,{b,c},d", budget), []string{"a", "{b,c}", "d"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	if budget.remaining != 91 {
		t.Fatalf("remaining=%d, want 91", budget.remaining)
	}
	budget.remaining = 1
	if got := parseCommaParts("a,{b,c},d", budget); got != nil || budget.remaining >= 0 {
		t.Fatalf("%v %d", got, budget.remaining)
	}
	if budget.remaining != -6 {
		t.Fatalf("remaining=%d, want -6", budget.remaining)
	}
}

func TestExpandBraceSequence(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"01..03", []string{"01", "02", "03"}},
		{"c..a", []string{"c", "b", "a"}},
		{"1..5..2", []string{"1", "3", "5"}},
		{"-02..0", []string{"-02", "-01", "000"}},
	} {
		if got := expandBraceSequence(tc.input, defaultBraceLimits()); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v", tc.input, got)
		}
	}
	limits := defaultBraceLimits()
	limits.budget.remaining = 2
	if got := expandBraceSequence("1..3", limits); got != nil || limits.budget.remaining != -1 {
		t.Fatalf("%v %d", got, limits.budget.remaining)
	}
	limits = defaultBraceLimits()
	limits.max = 2
	if got := expandBraceSequence("1..5", limits); !reflect.DeepEqual(got, []string{"1", "2"}) {
		t.Fatal(got)
	}
	limits = defaultBraceLimits()
	limits.max = 1
	if got := expandBraceSequence("1000000000000000000000..1000000000000000000000", limits); !reflect.DeepEqual(got, []string{"1e+21"}) {
		t.Fatal(got)
	}
}

func TestCombineBraceParts(t *testing.T) {
	limits := defaultBraceLimits()
	if got, want := combineBraceParts([]string{"a", "b"}, []string{"1", "2"}, "", limits), []string{"a1", "a2", "b1", "b2"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("%v", got)
	}
	limits = defaultBraceLimits()
	limits.maxLength = 3
	if got := combineBraceParts([]string{"😀"}, []string{"1", "2"}, "", limits); !reflect.DeepEqual(got, []string{"😀1"}) {
		t.Fatal(got)
	}
	limits = defaultBraceLimits()
	limits.dropEmpties = true
	limits.base = []int{0}
	if got := combineBraceParts([]string{""}, []string{"", "a"}, "", limits); !reflect.DeepEqual(got, []string{"a"}) || limits.budget.remaining != 19999999 {
		t.Fatalf("%v %d", got, limits.budget.remaining)
	}
}

func TestExpandBrace(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"x{a,b}y", []string{"xay", "xby"}},
		{"x{{a,b}}y", []string{"x{a}y", "x{b}y"}},
		{"${a,b}", []string{"${a,b}"}},
		{"{a,b}{1,2}", []string{"a1", "a2", "b1", "b2"}},
		{"{a,,b}", []string{"a", "b"}},
	} {
		if got := expandBrace(tc.input, defaultBraceLimits(), 0, true); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v want %v", tc.input, got, tc.want)
		}
	}
}

func TestExpandBraceTop(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  []string
	}{
		{"", []string{}},
		{"{README,README.*}", []string{"README", "README.*"}},
		{"{1..3}", []string{"1", "2", "3"}},
		{`a\{b\,c\}`, []string{"a{b,c}"}},
		{"x{a},b}", []string{"xa}", "xb"}},
		{"${a,b}", []string{"${a,b}"}},
	} {
		if got := expandBraceTop(tc.input); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q: %v want %v", tc.input, got, tc.want)
		}
	}
}

func TestMaskUnmatchedOpens(t *testing.T) {
	budget := &braceBudget{remaining: 100}
	if got := maskUnmatchedOpens("a{b", budget); got != "a\x00b" || budget.remaining != 97 {
		t.Fatalf("%q %d", got, budget.remaining)
	}
	budget.remaining = 100
	if got := maskUnmatchedOpens("😀{{x}", budget); got != "😀\x00{x}" || budget.remaining != 94 {
		t.Fatalf("%q %d", got, budget.remaining)
	}
}

func TestEscapeBraces(t *testing.T) {
	got := escapeBraces(`a\{b\,c\}`)
	want := "a" + braceEscOpen + "b" + braceEscComma + "c" + braceEscClose
	if got != want {
		t.Fatalf("%q != %q", got, want)
	}
	if strings.ContainsAny(got, "{},") {
		t.Fatalf("%q", got)
	}
	if got == `a\{b\,c\}` {
		t.Fatal("escapes unchanged")
	}
}

func TestUnescapeBraces(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`a\{b\,c\}`, `a{b,c}`},
		{`a\\{b}\.`, `a\{b}.`},
	} {
		if got := unescapeBraces(escapeBraces(tc.input)); got != tc.want {
			t.Fatalf("%q => %q want %q", tc.input, got, tc.want)
		}
	}
}

func TestBalancedBraceWithBudget(t *testing.T) {
	budget := &braceBudget{remaining: 100}
	got := balancedBraceWithBudget("a{b,c}d", "a{b,c}d", budget)
	if got == nil || got.pre != "a" || got.body != "b,c" || got.post != "d" || got.end != 5 || budget.remaining != 94 {
		t.Fatalf("%+v budget=%d", got, budget.remaining)
	}
	budget.remaining = -1
	if got := balancedBraceWithBudget("a{b,c}d", "a{b,c}d", budget); got != nil || budget.remaining != -1 {
		t.Fatalf("%+v %d", got, budget.remaining)
	}
	budget.remaining = 100
	got = balancedBraceWithBudget("{{a}", "{{a}", budget)
	if got == nil || !got.unmatched || got.body != "a" || budget.remaining != 96 {
		t.Fatalf("%+v %d", got, budget.remaining)
	}
	budget.remaining = 2
	if got := balancedBraceWithBudget("a{b,c}d", "a{b,c}d", budget); got != nil || budget.remaining != -4 {
		t.Fatalf("%+v %d", got, budget.remaining)
	}
}
