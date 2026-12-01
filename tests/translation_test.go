package tests

import (
	"reflect"
	"strings"
	"testing"

	config "config-to-toml/src"
	"github.com/pelletier/go-toml/v2"
)

func checkTOML(t *testing.T, got, want string) {
	t.Helper()
	var actual, expected map[string]any
	if err := toml.Unmarshal([]byte(got), &actual); err != nil {
		t.Fatalf("ошибка в выходном TOML: %v\n%s", err, got)
	}
	if err := toml.Unmarshal([]byte(want), &expected); err != nil {
		t.Fatalf("ошибка в ожидаемом TOML: %v", err)
	}
	if !reflect.DeepEqual(expected, actual) {
		t.Errorf("получено %#v, ожидалось %#v", actual, expected)
	}
}

func checkTranslation(t *testing.T, input, want string) {
	t.Helper()
	result, err := config.Translate(input)
	if err != nil {
		t.Fatalf("ошибка трансляции: %v", err)
	}
	checkTOML(t, result, want)
}

func TestValues(t *testing.T) {
	cases := []struct{ name, input, want string }{
		{"empty root", "{}", ""},
		{"signs and names", "{ A = +3.75; level_2 = -0.5; z0 = 0.0; }",
			"A = 3.75\nlevel_2 = -0.5\nz0 = 0.0"},
		{"empty containers", "{ items = '(); table = {}; }", "items = []\ntable = {}"},
		{"nested values", "{ a = '( '(1.0) { b = { c = '(2.0 3.0); }; } ); }",
			"a = [[1.0], { b = { c = [2.0, 3.0] } }]"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) { checkTranslation(t, tt.input, tt.want) })
	}
}

func TestExpressions(t *testing.T) {
	cases := []struct{ name, input, want string }{
		{"chain of constants",
			"def start := 2.5\ndef end := ?[start 1 +]\n{ result = ?[end -2 + start +]; }",
			"result = 4.0"},
		{"len array and dictionary",
			"def items := '( '(2.0 3.0) {} )\ndef view := { a = ?[items]; }\n" +
				"{ x = ?[items len() view len() +]; y = ?[ '() len]; }",
			"x = 3\ny = 0"},
		{"expression in nested containers",
			"def limits := { maximum = 3.0; }\n" +
				"{ rows = '( ?[limits] { n = ?[?[limits len()] 2 +]; } ); }",
			"rows = [{ maximum = 3.0 }, { n = 3 }]"},
		{"decimal addition", "{ x = ?[0.1 0.2 +]; }", "x = 0.3"},
		{"integer addition", "{ x = ?[-4 +6 +]; }", "x = 2"},
		{"len constant and operator",
			"def len := '(1.0 2.0)\n{ len = ?[len len()]; }",
			"len = 2"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) { checkTranslation(t, tt.input, tt.want) })
	}
}

func TestNumberBounds(t *testing.T) {
	checkTranslation(t, "{ hi = ?[9223372036854775807]; lo = ?[-9223372036854775808]; }",
		"hi = 9223372036854775807\nlo = -9223372036854775808")
	large := "1" + strings.Repeat("0", 308) + ".0"
	checkInvalid(t, []string{
		"{ x = ?[" + large + " " + large + " +]; }",
		"{ x = " + strings.Repeat("9", 310) + ".0; }",
		"{ x = 0." + strings.Repeat("0", 350) + "1; }",
	})
}

func checkInvalid(t *testing.T, inputs []string) {
	t.Helper()
	for _, source := range inputs {
		t.Run(source, func(t *testing.T) {
			got, err := config.Translate(source)
			if err == nil || got != "" {
				t.Errorf("ожидалась ошибка и пустой вывод, получено %q, %v", got, err)
			}
		})
	}
}

func TestSyntaxErrors(t *testing.T) {
	checkInvalid(t, []string{
		"", "{ n = 1.0 }", "{ n = '(1.0; }", "{ value = ?[1 2 +; }",
		"{ _name = 1.0; }", "{ 9x = 0.0; }", "{ n = 7; }",
		"{ n = 1.0e3; }", "{ n = .5; }", "{ n = 5.; }",
		"{ n = 1.0; } trailing", "def n = 1.0 {}", "{ n = [2.0]; }",
	})
}

func TestEvaluationErrors(t *testing.T) {
	checkInvalid(t, []string{
		"{ n = ?[missing]; }", "def a := ?[b] def b := 1.0 {}",
		"{ n = ?[]; }", "{ n = ?[1 2]; }", "{ n = ?[1 +]; }",
		"{ n = ?[len()]; }", "{ n = ?[2 len()]; }",
		"{ n = ?['(1.0) 2 +]; }", "{ n = ?[1 2 *]; }",
		"{ x = 1.0; x = 2.0; }", "def x := 1.0 def x := 2.0 {}",
		"{ x = ?[9223372036854775807 1 +]; }", "{ x = ?[-9223372036854775809]; }",
	})
}
