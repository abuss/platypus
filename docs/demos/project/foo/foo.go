// Package foo makes friendly greetings.
package foo

import "strings"

// Foo holds a greeting and says it to anyone.
type Foo struct {
	greeting string
}

// New returns a Foo that greets with the given word.
func New(greeting string) *Foo {
	return &Foo{greeting: greeting}
}

// Greet says the greeting to name, as in "hello, world".
func (f *Foo) Greet(name string) string {
	return f.greeting + ", " + name
}

// Words splits the greeting into its words.
func (f *Foo) Words() []string {
	return strings.Fields(f.greeting)
}
