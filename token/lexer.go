package jx

import (
	"fmt"
	"strings"
)

type Lexer struct {
	src []rune
	pos int
}

func NewLexer(sourceString string) Lexer {
	return Lexer{
		src: []rune(sourceString),
		pos: 0,
	}
}

func (l *Lexer) peek() rune {
	if l.pos >= len(l.src) {
		return rune(-1)
	}
	return l.src[l.pos]
}

func (l *Lexer) advance() rune {
	if l.pos >= len(l.src) {
		return rune(-1)
	}
	r := l.src[l.pos]
	l.pos += 1
	return r
}

func (l *Lexer) skipWhiteSpace() {
	for {
		r := l.peek()
		if r == rune(-1) {
			return
		}
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			l.advance()
		} else {
			return
		}
	}
}

/*
26}

first it->2 Good. Append it on sb
second -> 6 Same
}->Condition Failed. Lexer peek points to } break out. Returns Token{val:"26",type:TokenNum}

*/

func (l *Lexer) lexNumber() (Token, error) {
	// ., e, E, +, -.
	r := l.peek()
	var sb strings.Builder

	for r == '.' || r == 'e' || r == 'E' || r == '+' || r == '-' || (r >= '0' && r <= '9') {
		sb.WriteRune(r)
		l.advance()
		r = l.peek()
	}

	return Token{
		Kind: TokNumber,
		Val:  sb.String(),
	}, nil

}

func (l *Lexer) lexString() (Token, error) {
	l.advance()
	var sb strings.Builder
	for l.peek() != '"' {
		if l.peek() == rune(-1) {
			return Token{}, fmt.Errorf("String Interrupted, No Closing Braces")
		}
		sb.WriteRune(l.advance())
	}
	l.advance()
	return Token{
		Kind: TokString,
		Val:  sb.String(),
	}, nil
}

func (l *Lexer) lexKeyword(word string, kind TokenKind) (Token, error) {
	var sb strings.Builder
	count := 0
	for l.peek() != rune(-1) && count < len(word) {
		sb.WriteRune(l.peek())
		l.advance()
		count++
	}
	if sb.String() != word {
		return Token{}, fmt.Errorf("Invalid String Token Sent")
	}
	return Token{Kind: kind}, nil

}

func (l *Lexer) nextToken() (Token, error) {
	l.skipWhiteSpace()
	ch := l.peek()
	if ch == -1 {
		return Token{Kind: TokEOF}, nil
	}
	switch ch {
	case '{':
		l.advance()
		return Token{Kind: TokLBrace}, nil
	case '}':
		l.advance()
		return Token{Kind: TokRBrace}, nil
	case '[':
		l.advance()
		return Token{Kind: TokLBrack}, nil
	case ']':
		l.advance()
		return Token{Kind: TokRBrack}, nil
	case ':':
		l.advance()
		return Token{Kind: TokColon}, nil
	case ',':
		l.advance()
		return Token{Kind: TokComma}, nil
	case '"':
		return l.lexString()
	case 't':
		return l.lexKeyword("true", TokTrue)
	case 'f':
		return l.lexKeyword("false", TokFalse)
	case 'n':
		return l.lexKeyword("null", TokNull)
	default:
		if ch == '-' || (ch >= '0' && ch <= '9') {
			return l.lexNumber()
		}
		return Token{}, fmt.Errorf("unexpected character %q at pos %d", ch, l.pos)
	}
}

/*
create lexer
loop:
    call nextToken
    append to slice
    if TokEOF → break
return slice
*/

func (l *Lexer) Tokenise() ([]Token, error) {
	tokenList := []Token{}
	for {

		tok, err := l.nextToken()
		if err != nil {
			return []Token{}, err
		}
		if tok.Kind == TokEOF {
			return tokenList, nil
		} else {
			tokenList = append(tokenList, tok)
		}
	}

}
