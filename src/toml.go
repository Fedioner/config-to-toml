package config

import "strings"

func writeField(out *strings.Builder, f field) {
	out.WriteString(f.name)
	out.WriteString(" = ")
	writeValue(out, f.value)
}

func writeValue(out *strings.Builder, value any) {
	switch v := value.(type) {
	case number:
		out.WriteString(v.String())
	case []any:
		out.WriteByte('[')
		for i, item := range v {
			if i > 0 {
				out.WriteString(", ")
			}
			writeValue(out, item)
		}
		out.WriteByte(']')
	case table:
		out.WriteByte('{')
		for i, f := range v {
			if i > 0 {
				out.WriteString(", ")
			}
			writeField(out, f)
		}
		out.WriteByte('}')
	default:
		panic("неизвестный тип TOML")
	}
}
