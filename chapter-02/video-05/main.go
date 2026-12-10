package main

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func main() {
	s := "Aಅ🙂"
	fmt.Printf("Bytes: % X\n", []byte(s))
	fmt.Println("Length:", len(s), "Runes:", utf8.RuneCountInString(s))
	for i, r := range s {
		fmt.Printf("%d %U\n", i, r)
	}
	b := []byte("Go")
	b[0] = 'N'
	fmt.Println(string(b))
	r := []rune(s)
	r[0] = 'B'
	fmt.Println(string(r))
	fmt.Println("Byte slice valid:", utf8.ValidString(s[:2]))
	fmt.Println("Rune slice:", string([]rune(s)[:2]))
	bad := string([]byte{0xff})
	fmt.Println("Valid:", utf8.ValidString(bad))
	for _, r := range bad {
		fmt.Printf("%U\n", r)
	}
	fmt.Println(utf8.RuneCountInString("e\u0301"), utf8.RuneCountInString("\u00e9"))
	fmt.Println(strings.TrimSpace(" Go "), strings.Contains("Go", "G"), strings.ToUpper("Go"))
	fmt.Println(len("A🙂"), utf8.RuneCountInString("A🙂"))
}
