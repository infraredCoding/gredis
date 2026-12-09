package resp

type Kind byte

const (
	Simple  Kind = '+'
	Error   Kind = '-'
	Integer Kind = ':'
	Bulk    Kind = '$'
)

type Reply struct {
	Kind Kind
	Str  string
	Int  int64
	Null bool
}

func OK() Reply            { return Reply{Kind: Simple, Str: "OK"} }
func Str(s string) Reply   { return Reply{Kind: Bulk, Str: s} }
func Num(n int64) Reply    { return Reply{Kind: Integer, Int: n} }
func Nil() Reply           { return Reply{Kind: Bulk, Null: true} }
func Err(msg string) Reply { return Reply{Kind: Error, Str: msg} }
