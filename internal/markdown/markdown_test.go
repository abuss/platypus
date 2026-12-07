package markdown

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"platypus/internal/icons"
)

func plain(doc Doc) []string {
	out := make([]string, len(doc.Lines))
	for i, l := range doc.Lines {
		out[i] = ansi.Strip(l)
	}
	return out
}

func text(doc Doc) string { return strings.Join(plain(doc), "\n") }

func render(source string, width int) Doc { return Render(source, Options{Width: width}) }

func rowWith(t *testing.T, doc Doc, word string) (row, col int) {
	t.Helper()
	for y, line := range plain(doc) {
		if x := strings.Index(line, word); x >= 0 {
			return y, lipgloss.Width(line[:x])
		}
	}
	t.Fatalf("no %q in\n%s", word, text(doc))
	return 0, 0
}

func hotspotAt(spots []Hotspot, row, col int) (Hotspot, bool) {
	for _, s := range spots {
		if s.Row == row && col >= s.From && col < s.To {
			return s, true
		}
	}
	return Hotspot{}, false
}

func TestLinksShowOnlyTheirTextAndAreClickable(t *testing.T) {
	doc := render("Videos play when [FFmpeg](https://ffmpeg.org) is installed.\n\n```md\n[kept](https://example.com)\n```\n", 80)
	if strings.Contains(text(doc), "https://ffmpeg.org") {
		t.Fatalf("link should show only its text:\n%s", text(doc))
	}
	if !strings.Contains(text(doc), "[kept](https://example.com)") {
		t.Fatalf("links inside code stay as written:\n%s", text(doc))
	}
	row, col := rowWith(t, doc, "FFmpeg")
	if link, ok := hotspotAt(doc.Links, row, col+3); !ok || link.Target != "https://ffmpeg.org" {
		t.Fatalf("clicking the link text should find it, got %+v", doc.Links)
	}
	if _, ok := hotspotAt(doc.Links, row, col-3); ok {
		t.Fatal("plain text is not a link")
	}
}

func TestBareAndAngleLinksAreClickable(t *testing.T) {
	doc := render("See <https://go.dev> or https://example.com/x for more.\n", 80)
	for _, target := range []string{"https://go.dev", "https://example.com/x"} {
		row, col := rowWith(t, doc, target)
		if link, ok := hotspotAt(doc.Links, row, col+1); !ok || link.Target != target {
			t.Errorf("%s not clickable: %+v", target, doc.Links)
		}
	}
}

func TestParagraphsWrapWithinTheWidth(t *testing.T) {
	doc := render(strings.Repeat("word ", 40)+"\n", 30)
	for _, line := range plain(doc) {
		if lipgloss.Width(line) > 30 {
			t.Fatalf("line wider than 30: %q", line)
		}
	}
	if len(doc.Lines) < 7 {
		t.Fatalf("expected wrapping, got %d lines", len(doc.Lines))
	}
}

func TestBlocksAreSeparatedByOneBlankLine(t *testing.T) {
	lines := plain(render("First.\n\n\n\nSecond.\n", 40))
	if len(lines) != 3 || strings.TrimSpace(lines[1]) != "" {
		t.Fatalf("want text, one blank line, text; got %q", lines)
	}
}

func TestSectionHeadingsAreUnderlinedAcrossThePane(t *testing.T) {
	lines := plain(render("# Title\n\n## Install\n\nText.\n\n### Small\n\n```md\n## not a heading\n```\n", 40))
	rules := 0
	for _, line := range lines {
		if rule := strings.TrimSpace(line); len([]rune(rule)) >= 30 && strings.Trim(rule, "─") == "" {
			rules++
		}
		if strings.Contains(line, "#") && !strings.Contains(line, "not a heading") {
			t.Fatalf("heading markers should not show: %q", line)
		}
	}
	if rules != 2 {
		t.Fatalf("want rules under # and ## only, got %d:\n%s", rules, strings.Join(lines, "\n"))
	}
}

func TestListsShowBulletsNumbersAndNesting(t *testing.T) {
	doc := render("- one\n- two\n  - inner\n\n1. first\n2. second\n\n- [x] done\n- [ ] todo\n", 40)
	lines := plain(doc)
	for _, want := range []string{"• one", "• two", "◦ inner", "1. first", "2. second", "done", "todo"} {
		if !strings.Contains(text(doc), want) {
			t.Errorf("missing %q in\n%s", want, text(doc))
		}
	}
	_, outer := rowWith(t, doc, "• two")
	_, inner := rowWith(t, doc, "◦ inner")
	if inner <= outer {
		t.Fatalf("nested items should be indented:\n%s", strings.Join(lines, "\n"))
	}
	one, _ := rowWith(t, doc, "• one")
	two, _ := rowWith(t, doc, "• two")
	if two != one+1 {
		t.Fatalf("tight list items sit on consecutive lines:\n%s", strings.Join(lines, "\n"))
	}
}

func TestWrappedListItemsLineUpWithTheirText(t *testing.T) {
	doc := render("- "+strings.Repeat("long ", 12)+"\n", 30)
	lines := plain(doc)
	_, start := rowWith(t, doc, "long")
	if len(lines) < 2 || len(lines[1])-len(strings.TrimLeft(lines[1], " ")) != start {
		t.Fatalf("continuation should line up with the text:\n%s", strings.Join(lines, "\n"))
	}
}

func TestCodeBlocksSitInABoxWithACopyButton(t *testing.T) {
	doc := render("Intro.\n\n```sh\nmake install\n```\n\nMiddle.\n\n```go\nfmt.Println(1)\n```\n", 50)
	if strings.Count(text(doc), "╭") != 2 || strings.Count(text(doc), "╰") != 2 || !strings.Contains(text(doc), "make install") {
		t.Fatalf("each code block should be boxed:\n%s", text(doc))
	}
	var copied []string
	for y, line := range plain(doc) {
		if x := strings.Index(line, icons.UI().Copy); x >= 0 {
			spot, ok := hotspotAt(doc.Copies, y, lipgloss.Width(line[:x]))
			if !ok {
				t.Fatalf("copy button on row %d is not clickable", y)
			}
			copied = append(copied, spot.Target)
		}
	}
	if len(copied) != 2 || copied[0] != "make install" || copied[1] != "fmt.Println(1)" {
		t.Fatalf("copy buttons gave %q", copied)
	}
}

func TestCodeBoxesHaveNoBlankPaddingLinesAndWrapLongLines(t *testing.T) {
	doc := render("```go\na := 1\nb := 2\n"+strings.Repeat("x", 80)+"\n```\n", 40)
	lines := plain(doc)
	for _, line := range lines[1 : len(lines)-1] {
		if strings.TrimSpace(strings.Trim(line, " │")) == "" {
			t.Fatalf("blank line inside the box:\n%s", strings.Join(lines, "\n"))
		}
		if lipgloss.Width(line) > 40 {
			t.Fatalf("box wider than the pane: %q", line)
		}
	}
}

func TestTablesHaveBordersAHeaderRuleAndFitThePane(t *testing.T) {
	doc := render("| Package | What it does |\n| --- | --- |\n| `foo` | friendly greetings |\n| `bar` | "+strings.Repeat("counting words ", 6)+"|\n", 40)
	for _, want := range []string{"╭", "┬", "╮", "├", "┼", "┤", "╰", "┴", "╯", "Package", "foo", "friendly"} {
		if !strings.Contains(text(doc), want) {
			t.Fatalf("missing %q in\n%s", want, text(doc))
		}
	}
	for _, line := range plain(doc) {
		if lipgloss.Width(line) > 40 {
			t.Fatalf("table wider than the pane: %q", line)
		}
	}
	if strings.Count(text(doc), "├") != 1 {
		t.Fatalf("only the header has a rule under it:\n%s", text(doc))
	}
}

func TestTableColumnsAreAligned(t *testing.T) {
	doc := render("| L | R |\n| :-- | --: |\n| a | 1 |\n| bbbb | 22 |\n", 40)
	_, one := rowWith(t, doc, "1 ")
	_, twentyTwo := rowWith(t, doc, "22")
	if one != twentyTwo+1 {
		t.Fatalf("right-aligned numbers should end in the same column:\n%s", text(doc))
	}
}

func TestCenteredHTMLIsCentered(t *testing.T) {
	doc := render("<p align=\"center\">Hello</p>\n", 40)
	_, col := rowWith(t, doc, "Hello")
	if col < 15 || col > 20 {
		t.Fatalf("Hello should sit near the middle, at %d:\n%s", col, text(doc))
	}
}

func TestHTMLTableCellsSitSideBySideWithBorders(t *testing.T) {
	doc := render(`<table>
<tr>
<td><h3>Left</h3><p>One <kbd>ctrl</kbd> + <b>two</b></p></td>
<td><h3>Right</h3><p>Three <a href="https://example.com">site</a></p></td>
</tr>
<tr><td>c</td><td>d</td></tr>
</table>
`, 80)
	leftRow, _ := rowWith(t, doc, "Left")
	rightRow, rightCol := rowWith(t, doc, "Right")
	if leftRow != rightRow || rightCol < 35 {
		t.Fatalf("cells should share rows:\n%s", text(doc))
	}
	if strings.Contains(text(doc), "<") || strings.Contains(text(doc), "https://") {
		t.Fatalf("tags and link targets should not show:\n%s", text(doc))
	}
	for _, want := range []string{"╭", "┬", "╮", "├", "┼", "┤", "╰", "┴", "╯", "│"} {
		if !strings.Contains(text(doc), want) {
			t.Fatalf("missing %q in\n%s", want, text(doc))
		}
	}
	row, col := rowWith(t, doc, "site")
	if link, ok := hotspotAt(doc.Links, row, col); !ok || link.Target != "https://example.com" {
		t.Fatalf("links in HTML cells are clickable: %+v", doc.Links)
	}
}

func TestBadgesShowAsLabelsInsteadOfDisappearing(t *testing.T) {
	doc := render(`<a href="LICENSE"><img src="https://img.shields.io/badge/license-GPL--3.0-blue" alt="License"></a> <img src="https://img.shields.io/github/v/release/x/y" alt="Latest release">

- <img src="https://img.shields.io/badge/-555?logo=go" alt="Go"> [gopls](https://example.com)
`, 80)
	for _, want := range []string{"license", "GPL-3.0", "Latest release", "Go", "gopls"} {
		if !strings.Contains(text(doc), want) {
			t.Errorf("missing %q in\n%s", want, text(doc))
		}
	}
	if strings.Contains(text(doc), "<img") || strings.Contains(text(doc), "shields.io") {
		t.Fatalf("badge markup should not show:\n%s", text(doc))
	}
}

func TestGitHubAlertsRenderAsTitledBlocks(t *testing.T) {
	doc := render("Before.\n\n> [!WARNING]\n> Careful **now**.\n\nAfter.\n", 60)
	if strings.Contains(text(doc), "[!WARNING]") || !strings.Contains(text(doc), "Warning") || !strings.Contains(text(doc), "Careful now") {
		t.Fatalf("alert should show a title and its text:\n%s", text(doc))
	}
	for _, line := range plain(doc) {
		if strings.Contains(line, "Careful now") && !strings.Contains(line, "▎") {
			t.Fatalf("alert text should sit beside the alert bar: %q", line)
		}
	}
}

func TestQuotesHaveABar(t *testing.T) {
	doc := render("> quoted words\n", 40)
	row, _ := rowWith(t, doc, "quoted")
	if !strings.Contains(plain(doc)[row], "│") {
		t.Fatalf("quote should have a bar:\n%s", text(doc))
	}
}

func imagesFrom(drawn map[string]int) func(string, int) ([]string, bool) {
	return func(target string, width int) ([]string, bool) {
		rows, ok := drawn[target]
		if !ok {
			return nil, false
		}
		return strings.Split(strings.Repeat("▓▓▓▓\n", rows-1)+"▓▓▓▓", "\n"), true
	}
}

func TestLocalImagesAreDrawnAndRemoteOnesAreNot(t *testing.T) {
	images := imagesFrom(map[string]int{"shot.png": 3})
	doc := Render("# Title\n\n![a screenshot](./shot.png)\n\n![remote](https://example.com/x.png)\n\n```md\n![inside a fence](./shot.png)\n```\n", Options{Width: 60, Image: func(target string, width int) ([]string, bool) {
		return images(strings.TrimPrefix(target, "./"), width)
	}})
	if got := strings.Count(text(doc), "▓▓▓▓"); got != 3 {
		t.Fatalf("want one three-row image, got %d rows:\n%s", got, text(doc))
	}
	if !strings.Contains(text(doc), "![inside a fence](./shot.png)") {
		t.Fatalf("fenced image stays code:\n%s", text(doc))
	}
	if len(doc.Images) != 1 || doc.Images[0] != "./shot.png" {
		t.Fatalf("drawn images are listed, got %q", doc.Images)
	}
}

func TestPicturesShowTheirDarkVariantOnly(t *testing.T) {
	doc := Render(`<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="dark.png">
    <img src="light.png" alt="logo" height="80">
  </picture>
</p>
<img src="shot.png" alt="shot">
`, Options{Width: 60, Image: imagesFrom(map[string]int{"dark.png": 2, "light.png": 5, "shot.png": 1})})
	if got := strings.Count(text(doc), "▓▓▓▓"); got != 3 {
		t.Fatalf("want the dark logo (2 rows) and the shot (1 row), got %d rows:\n%s", got, text(doc))
	}
	if strings.Contains(text(doc), "light.png") || strings.Contains(text(doc), "logo") {
		t.Fatalf("the fallback must not show:\n%s", text(doc))
	}
}

func TestCodeRendersUnboxed(t *testing.T) {
	lines := Code(`{"accent": "#4fa3ff"}`, "json", "", 60)
	joined := ansi.Strip(strings.Join(lines, "\n"))
	if strings.Contains(joined, "╭") || !strings.Contains(joined, `"accent": "#4fa3ff"`) {
		t.Fatalf("code should render unboxed:\n%s", joined)
	}
}

func TestLabelsWiderThanTheirRoomAreCut(t *testing.T) {
	doc := render("<table><tr><td><img src=\"missing.gif\" alt=\""+strings.Repeat("very long words ", 8)+"\"></td><td>b</td></tr></table>\n", 40)
	for _, line := range plain(doc) {
		if lipgloss.Width(line) > 40 {
			t.Fatalf("a label overflowed its cell: %q", line)
		}
	}
}

func TestLargeCodeIsShownUncolouredSoItOpensAtOnce(t *testing.T) {
	defer lipgloss.SetColorProfile(lipgloss.ColorProfile())
	lipgloss.SetColorProfile(termenv.TrueColor)
	small := strings.Join(Code(`{"name": "platypus"}`, "json", "monokai", 80), "\n")
	large := strings.Join(Code(strings.Repeat(`{"name": "platypus"}`+"\n", colouredCodeChars/16+1), "json", "monokai", 80), "\n")
	if !strings.Contains(small, "\x1b[") {
		t.Fatal("small code is coloured")
	}
	if strings.Contains(large, "\x1b[") {
		t.Fatal("large code should skip colouring")
	}
}
