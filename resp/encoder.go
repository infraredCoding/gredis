package resp

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func Encode(w *bufio.Writer, r Reply) error {
	switch r.Kind {
	case Simple, Error:
		// Defense in depth: simple/error payloads must never contain CR/LF.
		s := strings.NewReplacer("\r", " ", "\n", " ").Replace(r.Str)
		w.WriteByte(byte(r.Kind))
		w.WriteString(s)
		w.WriteString("\r\n")

	case Integer:
		w.WriteByte(':')
		w.WriteString(strconv.FormatInt(r.Int, 10))
		w.WriteString("\r\n")

	case Bulk:
		if r.Null {
			w.WriteString("$-1\r\n")
			return nil
		}
		w.WriteByte('$')
		w.WriteString(strconv.Itoa(len(r.Str)))
		w.WriteString("\r\n")
		w.WriteString(r.Str)
		w.WriteString("\r\n")

	default:
		return fmt.Errorf("invalid reply kind %q", r.Kind)
	}
	return nil
}
