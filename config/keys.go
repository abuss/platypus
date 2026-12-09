package config

import (
	"fmt"
	"slices"
	"strings"
)

type keyBinding struct {
	Table  string
	Action string
}

// keyBindings maps every bindable name from the reference to the keymap table
// and internal action it runs.
var keyBindings = map[string]keyBinding{
	"save":                   {"global", "save"},
	"save_as":                {"global", "save_as"},
	"close_buffer":           {"global", "closeTab"},
	"new_buffer":             {"global", "newBuffer"},
	"next_buffer":            {"global", "nextTab"},
	"prev_buffer":            {"global", "prev_buffer"},
	"quit":                   {"global", "quit"},
	"suspend":                {"global", "suspend"},
	"global_search":          {"global", "globalSearch"},
	"command_palette":        {"global", "palette"},
	"recent_files":           {"global", "recent_files"},
	"code_action":            {"global", "codeAction"},
	"next_diagnostic":        {"global", "nextDiagnostic"},
	"prev_diagnostic":        {"global", "prevDiagnostic"},
	"diagnostics":            {"global", "diagnostics"},
	"markdown_preview":       {"global", "togglePreview"},
	"toggle_terminal":        {"global", "toggleTerminal"},
	"lazygit":                {"global", "lazygit"},
	"restart_lsp":            {"global", "restartServer"},
	"refresh_syntax":         {"global", "refresh_syntax"},
	"jump_back":              {"global", "jump_back"},
	"goto_def":               {"global", "goToDefinition"},
	"completion":             {"global", "complete"},
	"find":                   {"global", "find"},
	"help":                   {"global", "help"},
	"paste":                  {"global", "paste"},
	"format_document":        {"global", "format_document"},
	"open_sidebar_tree":      {"global", "toggleTree"},
	"open_sidebar_picker":    {"global", "open_sidebar_picker"},
	"enter_action_mode":      {"global", "enter_action_mode"},
	"enter_edit_mode":        {"global", "enter_edit_mode"},
	"resize_sidebar.grow":    {"global", "resize_sidebar.grow"},
	"resize_sidebar.shrink":  {"global", "resize_sidebar.shrink"},
	"resize_terminal.grow":   {"global", "resize_terminal.grow"},
	"resize_terminal.shrink": {"global", "resize_terminal.shrink"},

	"indent":         {"editor", "indent"},
	"insert_newline": {"editor", "newline"},
	"backspace":      {"editor", "deleteBackward"},
	"delete":         {"editor", "deleteForward"},
	"undo":           {"editor", "undo"},
	"redo":           {"editor", "redo"},

	"select_line":       {"action", "selectLine"},
	"expand_line":       {"action", "expandSelection"},
	"begin_select_char": {"action", "beginSelectChar"},
	"jump_char":         {"action", "jumpForward"},
	"jump_char_back":    {"action", "jumpBackward"},
	"object_prefix":     {"action", "objectPrefix"},
	"yank":              {"action", "yank"},
	"paste_after":       {"action", "pasteAfter"},
	"paste_before":      {"action", "pasteBefore"},
	"delete_selection":  {"action", "deleteSelection"},
	"change":            {"action", "change"},
	"find_next":         {"action", "findNext"},
	"find_prev":         {"action", "findPrev"},
}

// keyMoves maps each reference motion to its plain and extending editor actions.
var keyMoves = map[string][2]string{
	"left":         {"cursorLeft", "selectLeft"},
	"right":        {"cursorRight", "selectRight"},
	"up":           {"cursorUp", "selectUp"},
	"down":         {"cursorDown", "selectDown"},
	"pageup":       {"pageUp", "pageUp"},
	"pagedown":     {"pageDown", "pageDown"},
	"word_next":    {"nextWord", "nextWord"},
	"word_prev":    {"prevWord", "prevWord"},
	"line_start":   {"lineStart", "selectLineStart"},
	"line_end":     {"lineEnd", "selectLineEnd"},
	"buffer_start": {"documentStart", "documentStart"},
	"buffer_end":   {"documentEnd", "documentEnd"},
}

func init() {
	for move, actions := range keyMoves {
		keyBindings["move."+move] = keyBinding{"editor", actions[0]}
		keyBindings["move."+move+".extend"] = keyBinding{"editor", actions[1]}
	}
}

func (k Keymap) table(name string) (map[string]string, bool) {
	switch name {
	case "global":
		return k.Global, true
	case "editor":
		return k.Editor, true
	case "tree":
		return k.Tree, true
	case "action":
		return k.Action, true
	case "edit":
		return k.Edit, true
	}
	return nil, false
}

// namedTokens are the reference key tokens and the name the terminal gives them.
var namedTokens = map[string]string{
	"space": " ", "enter": "enter", "tab": "tab", "esc": "esc",
	"backspace": "backspace", "delete": "delete", "up": "up", "down": "down",
	"left": "left", "right": "right", "home": "home", "end": "end",
	"pageup": "pgup", "pagedown": "pgdown",
}

const shiftedDigits = "!@#$%^&*("

// parseKeySpec turns "C-S-End" into the key string the keymaps use.
func parseKeySpec(spec string) (string, error) {
	spec = strings.TrimSpace(spec)
	if spec == "" {
		return "", fmt.Errorf("empty key spec")
	}
	var modifiers []string
	shift := false
	for {
		var rest string
		var found bool
		if rest, found = strings.CutPrefix(spec, "C-"); found {
			modifiers = append(modifiers, "ctrl+")
		} else if rest, found = strings.CutPrefix(spec, "A-"); found {
			modifiers = append(modifiers, "alt+")
		} else if rest, found = strings.CutPrefix(spec, "S-"); found {
			modifiers = append(modifiers, "shift+")
			shift = true
		} else {
			break
		}
		spec = rest
	}
	if spec == "" {
		return "", fmt.Errorf("%q has no key", strings.TrimSpace(spec))
	}
	if len([]rune(spec)) > 1 {
		token, known := namedTokens[strings.ToLower(spec)]
		if !known {
			return "", fmt.Errorf("%q is not a key or named token", spec)
		}
		if token == " " && len(modifiers) > 0 {
			token = "space"
		}
		return strings.Join(modifiers, "") + token, nil
	}
	r := shiftedRune([]rune(spec)[0], shift)
	// The terminal reports a shifted character key as the shifted glyph, so only
	// named function tokens keep the shift modifier.
	if len(modifiers) > 0 && r == ' ' {
		return strings.Join(modifiers, "") + "space", nil
	}
	return strings.Join(withoutModifier(modifiers, "shift+"), "") + string(r), nil
}

// shiftedRune maps a character to the glyph the terminal reports when Shift is held.
func shiftedRune(r rune, shift bool) rune {
	switch {
	case !shift:
		return r
	case r >= 'a' && r <= 'z':
		return r - 'a' + 'A'
	case r >= '1' && r <= '9':
		return rune(shiftedDigits[r-'1'])
	case r == '0':
		return ')'
	case r == '-':
		return '_'
	case r == '=':
		return '+'
	}
	return r
}

func withoutModifier(modifiers []string, unwanted string) []string {
	return slices.DeleteFunc(slices.Clone(modifiers), func(modifier string) bool { return modifier == unwanted })
}
