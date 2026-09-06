// This is a "stub" file.  It's a little start on your solution.
// It's not a complete solution though; you have to write some code.

// Package acronym should have a package comment that summarizes what it's about.
// https://golang.org/doc/effective_go.html#commentary
package acronym

import (
	"strings"
	"unicode"
)

// Abbreviate should have a comment documenting it.
func Abbreviate(s string) string {
	acronym := strings.Builder{}
	words := strings.FieldsFunc(s, func(r rune) bool {
		return unicode.IsSpace(r) || r == '-'
	})
	for _, word := range words {
		acronym.WriteString(findFirstAlphabetic(word))
	}
	return acronym.String()
}

func findFirstAlphabetic(s string) string {
	for _, c := range s {
		if unicode.IsLetter(c) {
			return string(unicode.ToUpper(c))
		}
	}
	return ""
}
