// Package bar counts and picks words.
package bar

// Count returns how many items there are.
func Count(items []string) int {
	return len(items)
}

// Longest returns the longest item, or "" when there are none.
func Longest(items []string) string {
	longest := ""
	for _, item := range items {
		if len(item) > len(longest) {
			longest = item
		}
	}
	return longest
}
