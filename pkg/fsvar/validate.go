package fsvar

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const forbidden = "'\"\\`,;[]{}<>^|$"

func ValidateName(name string) error {
	if name == "" || !isLetter(name[0]) {
		return &Error{name, ErrName}
	}

	for i := 1; i < len(name); i++ {
		c := name[i]
		if !isLetter(c) && !isDigit(c) && c != '_' && c != '-' {
			return &Error{name, ErrName}
		}
	}

	return nil
}

func ValidateValue(value string) error {
	if !utf8.ValidString(value) ||
		strings.ContainsAny(value, forbidden) ||
		strings.IndexFunc(value, unicode.IsControl) >= 0 ||
		strings.Contains(value, ":_:") ||
		strings.HasPrefix(value, "ARRAY::") {
		return ErrValue
	}

	return nil
}

func ValidateDestination(dst string) error {
	if dst == "" {
		return ErrDestination
	}

	for i := range len(dst) {
		c := dst[i]
		if !isLetter(c) && !isDigit(c) && strings.IndexByte("+*#.@_-", c) < 0 {
			return ErrDestination
		}
	}

	return nil
}

func SanitizeName(name string) string {
	name = strings.ToValidUTF8(name, "")
	name = strings.Map(func(r rune) rune {
		switch {
		case r == '\'':
			return 'ʼ'
		case unicode.IsControl(r) || strings.ContainsRune(forbidden, r):
			return ' '
		}

		return r
	}, name)

	name = strings.ReplaceAll(name, ":_:", " ")
	if strings.HasPrefix(name, "ARRAY::") {
		name = " " + name
	}

	return name
}

func isLetter(c byte) bool { return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' }
func isDigit(c byte) bool  { return c >= '0' && c <= '9' }
