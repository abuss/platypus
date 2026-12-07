package icons

import (
	"encoding/base64"
	"regexp"
	"strings"
)

var (
	bundlesNerdFont  = map[string]bool{"ghostty": true, "wezterm": true, "kitty": true}
	readsProfileFont = map[string]bool{"iTerm.app": true, "Apple_Terminal": true}
	// Nerd Font names end in NerdFont, NerdFontMono, NF, NFM or NFP, as in
	// JetBrainsMonoNFM-Regular or iTerm2's "SymbolsNFM 12".
	nerdFontName = regexp.MustCompile(`NerdFont|NF[MP]?\b`)
)

// HasNerdFont reports whether the terminal can draw Nerd Font symbols: some
// ship them, while iTerm2 and Terminal.app draw them only from the profile
// font that profileFonts reads for them.
func HasNerdFont(getenv func(string) string, profileFonts func(program string) string) bool {
	program, term := getenv("TERM_PROGRAM"), getenv("TERM")
	if readsProfileFont[program] {
		return UsesNerdFont(profileFonts(program))
	}
	return bundlesNerdFont[strings.ToLower(program)] || getenv("KITTY_WINDOW_ID") != "" ||
		strings.Contains(term, "ghostty") || strings.Contains(term, "kitty")
}

// shortcut: true when any profile uses a Nerd Font, not just the one running platypus; read the active profile if people mix fonts.
func UsesNerdFont(profiles string) bool { return nerdFontName.MatchString(profiles) }

var plistData = regexp.MustCompile(`(?s)<data>(.*?)</data>`)

// ArchivedText decodes the data blobs of a plist in XML form, where
// Terminal.app keeps each profile's font as an archived NSFont.
func ArchivedText(plistXML string) string {
	var text strings.Builder
	for _, blob := range plistData.FindAllStringSubmatch(plistXML, -1) {
		decoded, _ := base64.StdEncoding.DecodeString(strings.Join(strings.Fields(blob[1]), ""))
		text.Write(decoded)
	}
	return text.String()
}

const unknownGlyph = '•'

// PlainGlyphs swaps every Nerd Font glyph in a screen for its one-cell stand-in.
func PlainGlyphs(table map[string]string) func(string) string {
	stand := map[rune]rune{}
	for nerd, plain := range table {
		stand[[]rune(nerd)[0]] = []rune(plain)[0]
	}
	return func(screen string) string {
		return strings.Map(func(r rune) rune {
			if !isNerd(r) {
				return r
			}
			if p, ok := stand[r]; ok {
				return p
			}
			return unknownGlyph
		}, screen)
	}
}

// Nerd Fonts live in the BMP private use area and plane 15; plane 16 is kept
// for image placeholders.
func isNerd(r rune) bool { return r >= 0xe000 && r <= 0xf8ff || r >= 0xf0000 && r <= 0xfffff }
