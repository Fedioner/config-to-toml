%{
package config
%}

%union {
	tok      token
	node     Node
	nodes    []Node
	binding  Binding
	bindings []Binding
}

%token <tok> NAME DEF LENCALL DECIMAL INTEGER ARRAY EXPR ASSIGN
%token <tok> '{' '}' ')' ']' ';' '=' '+'
%token UNKNOWN
%type <tok> name
%type <node> value dictionary operand
%type <nodes> values operands
%type <binding> field definition
%type <bindings> fields definitions

%%

document:
	definitions dictionary {
		yylex.(*lexer).document = Document{Definitions: $1, Root: $2}
	}

definitions:
	  /* empty */            { $$ = nil }
	| definitions definition { $$ = append($1, $2) }

definition:
	DEF name ASSIGN value { $$ = Binding{Name: $2.text, Pos: $2.pos, Value: $4} }

name:
	  NAME
	| DEF

dictionary:
	'{' fields '}' { $$ = Node{Kind: "dictionary", Pos: $1.pos, Fields: $2} }

fields:
	  /* empty */  { $$ = nil }
	| fields field { $$ = append($1, $2) }

field:
	name '=' value ';' { $$ = Binding{Name: $1.text, Pos: $1.pos, Value: $3} }

value:
	  DECIMAL           { $$ = Node{Kind: "number", Pos: $1.pos, Text: $1.text} }
	| dictionary        { $$ = $1 }
	| ARRAY values ')'  { $$ = Node{Kind: "array", Pos: $1.pos, Items: $2} }
	| EXPR operands ']' { $$ = Node{Kind: "expression", Pos: $1.pos, Items: $2} }

values:
	  /* empty */  { $$ = nil }
	| values value { $$ = append($1, $2) }

operands:
	  /* empty */      { $$ = nil }
	| operands operand { $$ = append($1, $2) }

operand:
	  value   { $$ = $1 }
	| INTEGER { $$ = Node{Kind: "number", Pos: $1.pos, Text: $1.text} }
	| name    { $$ = Node{Kind: "reference", Pos: $1.pos, Text: $1.text} }
	| LENCALL { $$ = Node{Kind: "operator", Pos: $1.pos, Text: "len"} }
	| '+'     { $$ = Node{Kind: "operator", Pos: $1.pos, Text: "+"} }

%%
