package jx

type TokenKind int

const (
	TokLBrace TokenKind = iota // {
	TokRBrace                  // }
	TokLBrack                  // [
	TokRBrack                  // ]
	TokColon                   // :
	TokComma                   // ,
	TokString                  // "..."
	TokNumber                  // 42, -3.14
	TokTrue                    // true
	TokFalse                   // false
	TokNull                    // null
	TokEOF                     // end of input
)

// Once you've typed it, answer these two questions before we move on:

// Why does TokString need a Val field but TokLBrace doesn't?
// Why is there a TokEOF — what would break without it?

type Token struct {
	Kind TokenKind
	Val  string
}

func (k TokenKind) String() string {
	return [...]string{
		"{", "}", "[", "]", ":", ",",
		"STRING", "NUMBER", "true", "false", "null", "EOF",
	}[k]
}

/*
.
The lexer has one job: walk through the source string character by character and produce tokens one at a time.
It needs to do three things:

Look at the current character — without consuming it. This is peek(). You need to see what's coming
 to decide what kind of token you're building.
Consume a character — move forward. This is advance(). Once you know what you're dealing
with,you eat the character.
Repeat — until the source is exhausted, then emit TokEOF.
*/
