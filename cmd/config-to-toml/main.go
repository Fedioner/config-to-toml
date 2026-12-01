// Command config-to-toml translates a configuration from stdin to TOML.
package main

import (
	"fmt"
	"io"
	"os"

	config "config-to-toml/src"
)

func run(input io.Reader, output io.Writer) error {
	source, err := io.ReadAll(input)
	if err != nil {
		return fmt.Errorf("чтение входных данных: %w", err)
	}
	result, err := config.Translate(string(source))
	if err != nil {
		return err
	}
	_, err = io.WriteString(output, result)
	return err
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
