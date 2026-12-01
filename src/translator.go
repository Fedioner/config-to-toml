package config

import (
	"math/big"
	"strings"
)

type field struct {
	name  string
	value any
}

type table []field

type evaluator struct {
	source    string
	constants map[string]any
}

// Translate вычисляет константы документа и возвращает конфигурацию в TOML.
func Translate(source string) (string, error) {
	doc, err := ParseDocument(source)
	if err != nil {
		return "", err
	}
	e := evaluator{source: source, constants: make(map[string]any)}
	for _, def := range doc.Definitions {
		if _, exists := e.constants[def.Name]; exists {
			return "", errorAt(source, def.Pos, "повторное объявление константы "+def.Name)
		}
		value, err := e.evaluate(def.Value)
		if err != nil {
			return "", err
		}
		e.constants[def.Name] = value
	}
	fields, err := e.dictionary(doc.Root.Fields)
	if err != nil {
		return "", err
	}
	var result strings.Builder
	for _, f := range fields {
		writeField(&result, f)
		result.WriteByte('\n')
	}
	return result.String(), nil
}

func (e evaluator) evaluate(n Node) (any, error) {
	switch n.Kind {
	case "number":
		v, err := readNumber(n.Text)
		if err != nil {
			return nil, errorAt(e.source, n.Pos, err.Error())
		}
		return v, nil
	case "reference":
		v, exists := e.constants[n.Text]
		if !exists {
			return nil, errorAt(e.source, n.Pos, "неизвестная константа "+n.Text)
		}
		return v, nil
	case "array":
		return e.array(n.Items)
	case "dictionary":
		return e.dictionary(n.Fields)
	case "expression":
		return e.expression(n)
	default:
		return nil, errorAt(e.source, n.Pos, "неизвестный тип значения")
	}
}

func (e evaluator) array(items []Node) ([]any, error) {
	values := make([]any, 0, len(items))
	for _, item := range items {
		value, err := e.evaluate(item)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func (e evaluator) dictionary(fields []Binding) (table, error) {
	values := make(table, 0, len(fields))
	seen := make(map[string]bool)
	for _, f := range fields {
		if seen[f.Name] {
			return nil, errorAt(e.source, f.Pos, "повтор ключа "+f.Name)
		}
		value, err := e.evaluate(f.Value)
		if err != nil {
			return nil, err
		}
		seen[f.Name] = true
		values = append(values, field{name: f.Name, value: value})
	}
	return values, nil
}

func (e evaluator) expression(n Node) (any, error) {
	var stack []any
	_, lenDefined := e.constants["len"]
	for _, token := range n.Items {
		shortLen := token.Kind == "reference" && token.Text == "len" && !lenDefined
		if token.Kind == "operator" || shortLen {
			next, err := e.operate(token, stack)
			if err != nil {
				return nil, err
			}
			stack = next
			continue
		}
		value, err := e.evaluate(token)
		if err != nil {
			return nil, err
		}
		stack = append(stack, value)
	}
	if len(stack) != 1 {
		return nil, errorAt(e.source, n.Pos, "выражение должно дать ровно одно значение")
	}
	return stack[0], nil
}

func (e evaluator) operate(op Node, stack []any) ([]any, error) {
	const addArity = 2
	end := len(stack)
	if op.Text == "len" {
		if end == 0 {
			return nil, errorAt(e.source, op.Pos, "для len() нужен операнд")
		}
		size, err := e.length(op.Pos, stack[end-1])
		if err != nil {
			return nil, err
		}
		stack[end-1] = number{value: big.NewRat(int64(size), 1)}
		return stack, nil
	}
	if end < addArity {
		return nil, errorAt(e.source, op.Pos, "для + нужны два операнда")
	}
	left, leftOK := stack[end-2].(number)
	right, rightOK := stack[end-1].(number)
	if !leftOK || !rightOK {
		return nil, errorAt(e.source, op.Pos, "складывать можно только числа")
	}
	sum, err := left.plus(right)
	if err != nil {
		return nil, errorAt(e.source, op.Pos, err.Error())
	}
	stack[end-2] = sum
	return stack[:end-1], nil
}

func (e evaluator) length(pos int, value any) (int, error) {
	switch v := value.(type) {
	case []any:
		return len(v), nil
	case table:
		return len(v), nil
	default:
		return 0, errorAt(e.source, pos, "len() принимает массив или словарь")
	}
}
