package main

import (
	jx "Srbh117/jx/token"
	"fmt"
)

func main() {
	l := jx.NewLexer(`{"name": "Doja", "age": 25}`)
	tk, err := l.Tokenise()
	if err != nil {
		fmt.Printf(err.Error())
	}
	var m map[string]any

	for _, v := range tk {
		fmt.Println("Kind:", v.Kind.String(), "Val:", v.Val)
	}
}
