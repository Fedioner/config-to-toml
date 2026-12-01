package tests

import (
	"bytes"
	"os/exec"
	"strings"
	"testing"
)

func runCLI(input string) (string, string, error) {
	cmd := exec.Command("go", "run", "./cmd/config-to-toml")
	cmd.Dir = ".."
	cmd.Stdin = strings.NewReader(input)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

func TestCLI(t *testing.T) {
	stdout, stderr, err := runCLI("def base := 4.0\n{ total = ?[base 1 +]; }")
	if err != nil || stderr != "" {
		t.Fatalf("ошибка запуска: %v\n%s", err, stderr)
	}
	checkTOML(t, stdout, "total = 5.0")
}

func TestCLIError(t *testing.T) {
	cases := []struct{ source, location string }{
		{"{ ok = 1.0;\n bad = ; }", "строка 2, столбец 8"},
		{"{ ok = 1.0;\n bad = ?[a]; }", "строка 2, столбец 10"},
	}
	for _, tt := range cases {
		t.Run(tt.source, func(t *testing.T) {
			stdout, stderr, err := runCLI(tt.source)
			if err == nil || stdout != "" {
				t.Errorf("ожидалась ошибка и пустой stdout, получено %v, %q", err, stdout)
			}
			if !strings.Contains(stderr, tt.location) {
				t.Errorf("ожидались координаты %q в stderr: %q", tt.location, stderr)
			}
		})
	}
}
