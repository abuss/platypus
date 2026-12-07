package markdown

import (
	"net/url"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

const badgeLabelColor = "#555555"

var shieldsColors = map[string]string{
	"brightgreen": "#44cc11", "green": "#97ca00", "yellow": "#dfb317", "yellowgreen": "#a4a61d", "orange": "#fe7d37",
	"red": "#e05d44", "blue": "#007ec6", "lightgrey": "#9f9f9f", "grey": "#555555", "gray": "#555555", "success": "#44cc11",
	"important": "#fe7d37", "critical": "#e05d44", "informational": "#007ec6", "inactive": "#9f9f9f",
}

// badge draws a web image as a coloured label: shields.io badges show their own text, others their alt text.
func badge(src, alt string) string {
	label, message, color := shieldsBadge(src)
	if label == "" && message == "" {
		return pill("", alt, badgeLabelColor)
	}
	return pill(label, message, color)
}

func shieldsBadge(src string) (label, message, color string) {
	address, err := url.Parse(src)
	if err != nil || !strings.HasSuffix(address.Host, "shields.io") || !strings.HasPrefix(address.Path, "/badge/") {
		return "", "", ""
	}
	fields := splitShields(strings.TrimPrefix(address.EscapedPath(), "/badge/"))
	switch len(fields) {
	case 3:
		label, message, color = fields[0], fields[1], fields[2]
	case 2:
		message, color = fields[0], fields[1]
	}
	if named, ok := shieldsColors[color]; ok {
		color = named
	} else if color != "" && !strings.HasPrefix(color, "#") {
		color = "#" + color
	}
	return label, message, color
}

// shields.io writes a literal dash as "--", an underscore as "__" and a space as "_" or %20.
func splitShields(path string) []string {
	path = strings.NewReplacer("--", "\x00", "__", "\x01").Replace(path)
	fields := strings.Split(path, "-")
	for i, field := range fields {
		field = strings.NewReplacer("\x00", "-", "\x01", "_", "_", " ").Replace(field)
		fields[i], _ = url.PathUnescape(field)
	}
	return fields
}

func pill(label, message, color string) string {
	text := lipgloss.NewStyle().Foreground(lipgloss.Color("#ffffff"))
	if label == "" {
		return text.Background(lipgloss.Color(color)).Render(" " + message + " ")
	}
	return text.Background(lipgloss.Color(badgeLabelColor)).Render(" "+label+" ") +
		text.Background(lipgloss.Color(color)).Render(" "+message+" ")
}
