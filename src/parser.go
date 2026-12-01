// Package config разбирает конфигурационный язык варианта 6.
package config

//go:generate go run golang.org/x/tools/cmd/goyacc -l -v= -o parser_generated.go grammar.y

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Node хранит вид значения, его содержимое и смещение в байтах.
type Node struct {
	Kind, Text string
	Pos        int
	Items      []Node
	Fields     []Binding
}

// Binding связывает имя константы или ключ словаря со значением.
type Binding struct {
	Name  string
	Pos   int
	Value Node
}

// Document объединяет объявления констант и корневой словарь.
type Document struct {
	Definitions []Binding
	Root        Node
}

type token struct {
	text string
	pos  int
}

var tokenPattern = regexp.MustCompile(
	"^(len\\(\\)|[a-zA-Z][_a-zA-Z0-9]*|[+-]?[0-9]+(\\.[0-9]+)?|" +
		":=|'\\(|\\?\\[|[{};)\\]=+])",
)

var symbols = map[string]int{
	"def": DEF, "len()": LENCALL, ":=": ASSIGN,
	"'(": ARRAY, "?[": EXPR, "{": '{', "}": '}', ")": ')',
	"]": ']', ";": ';', "=": '=', "+": '+',
}

type lexer struct {
	source   string
	next     int
	current  token
	document Document
	err      error
}

func tokenKind(text string) int {
	if symbol, ok := symbols[text]; ok {
		return symbol
	}
	if strings.Contains(text, ".") {
		return DECIMAL
	}
	if strings.ContainsRune("+-0123456789", rune(text[0])) {
		return INTEGER
	}
	return NAME
}

// Lex передаёт очередной токен с его позицией сгенерированному парсеру.
func (l *lexer) Lex(value *yySymType) int {
	rest := strings.TrimLeftFunc(l.source[l.next:], unicode.IsSpace)
	l.current = token{pos: len(l.source) - len(rest)}
	if rest == "" {
		return 0
	}
	l.current.text = tokenPattern.FindString(rest)
	if l.current.text == "" {
		letter, _ := utf8.DecodeRuneInString(rest)
		message := fmt.Sprintf("неизвестный символ %q", letter)
		l.err = errorAt(l.source, l.current.pos, message)
		return UNKNOWN
	}
	l.next = l.current.pos + len(l.current.text)
	value.tok = l.current
	return tokenKind(l.current.text)
}

// Error добавляет к сообщению парсера токен и его координаты.
func (l *lexer) Error(_ string) {
	if l.err != nil {
		return
	}
	message := "синтаксическая ошибка: неожиданный конец ввода"
	if l.current.text != "" {
		message = fmt.Sprintf(
			"синтаксическая ошибка: неожиданный токен %q", l.current.text,
		)
	}
	l.err = errorAt(l.source, l.current.pos, message)
}

func errorAt(source string, pos int, message string) error {
	prefix := source[:pos]
	line := strings.Count(prefix, "\n") + 1
	lineStart := strings.LastIndexByte(prefix, '\n') + 1
	column := utf8.RuneCountInString(prefix[lineStart:]) + 1
	return fmt.Errorf("строка %d, столбец %d: %s", line, column, message)
}

// ParseDocument строит дерево всего документа либо возвращает ошибку.
func ParseDocument(source string) (Document, error) {
	input := &lexer{source: source}
	yyParse(input)
	return input.document, input.err
}
