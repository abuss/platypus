package ui

import "unicode"

func ActionLabel(action string) string {
	var out []rune
	for i, r := range action {
		switch {
		case i == 0:
			r = unicode.ToUpper(r)
		case unicode.IsUpper(r):
			out, r = append(out, ' '), unicode.ToLower(r)
		}
		out = append(out, r)
	}
	return string(out)
}

var keyNames = map[string]string{" ": "space", "ctrl+@": "ctrl+space", "ctrl+_": "ctrl+/"}

func KeyLabel(key string) string {
	if name, renamed := keyNames[key]; renamed {
		return name
	}
	return key
}
