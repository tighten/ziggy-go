package ziggy_test

import (
	"testing"

	"github.com/tighten/ziggy-go"
)

func TestMatch(t *testing.T) {
	tests := []struct {
		pattern, name string
		want          bool
	}{
		{"posts.*", "posts.index", true},
		{"*.index", "admin.users.index", true},
		{"admin.*.show", "admin.users.show", true},
		{"*", "home", true},
		{"home", "home", true},
		{"home", "homes", false},
		{"posts.*", "admin.posts.index", false},
		{"a*a", "a", false},
		{"Posts.*", "posts.index", false},
	}

	for _, test := range tests {
		if got := ziggy.Match(test.pattern, test.name); got != test.want {
			t.Errorf("Match(%q, %q) = %v, want %v", test.pattern, test.name, got, test.want)
		}
	}
}

func TestIncludes(t *testing.T) {
	tests := []struct {
		patterns []string
		name     string
		want     bool
	}{
		{[]string{"posts.*", "home"}, "home", true},
		{[]string{"posts.*", "home"}, "admin.users.index", false},
		{[]string{"admin.*", "!admin.users.show"}, "admin.users.index", true},
		{[]string{"admin.*", "!admin.users.show"}, "admin.users.show", false},
		{[]string{"!admin.*"}, "posts.index", true},
		{[]string{"!admin.*"}, "admin.users.index", false},
	}

	for _, test := range tests {
		if got := ziggy.Includes(test.patterns, test.name); got != test.want {
			t.Errorf("Includes(%q, %q) = %v, want %v", test.patterns, test.name, got, test.want)
		}
	}
}
