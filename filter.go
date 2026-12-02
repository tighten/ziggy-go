package ziggy

import (
	"errors"
	"fmt"
	"strings"
)

// ErrOnlyAndExcept means both Only and Except are set, which PHP Ziggy would
// silently resolve by ignoring both.
var ErrOnlyAndExcept = errors.New("ziggy: Only and Except can't both be set")

// filter keeps the routes that the group, or else Only or Except, select. A
// group replaces Only and Except.
func (z *Ziggy) filter(routes []Route, group string) ([]Route, error) {
	keep := func(include func(name string) bool) []Route {
		var kept []Route
		for _, route := range routes {
			if include(route.Name) {
				kept = append(kept, route)
			}
		}

		return kept
	}

	if group != "" {
		patterns, ok := z.groups[group]
		if !ok {
			return nil, fmt.Errorf("ziggy: there is no group named %q", group)
		}

		return keep(func(name string) bool { return Includes(patterns, name) }), nil
	}

	switch {
	case len(z.only) > 0 && len(z.except) > 0:
		return nil, ErrOnlyAndExcept
	case len(z.only) > 0:
		return keep(func(name string) bool { return Includes(z.only, name) }), nil
	case len(z.except) > 0:
		return keep(func(name string) bool {
			for _, pattern := range z.except {
				if Match(pattern, name) {
					return false
				}
			}

			return true
		}), nil
	}

	return routes, nil
}

// Includes reports whether include patterns select the name. A pattern
// starting with ! excludes the names it matches, and when every pattern does,
// every other name is included.
func Includes(patterns []string, name string) bool {
	excludesOnly := true
	included := false
	for _, pattern := range patterns {
		if negated, ok := strings.CutPrefix(pattern, "!"); ok {
			if Match(negated, name) {
				return false
			}
			continue
		}
		excludesOnly = false
		if Match(pattern, name) {
			included = true
		}
	}

	return excludesOnly || included
}

// Match reports whether the name matches a pattern in which * matches any
// text, dots included, as Laravel's Str::is does.
func Match(pattern, name string) bool {
	first, rest, ok := strings.Cut(pattern, "*")
	if !ok {
		return pattern == name
	}
	remaining, ok := strings.CutPrefix(name, first)
	if !ok {
		return false
	}

	parts := strings.Split(rest, "*")
	last := parts[len(parts)-1]
	for _, part := range parts[:len(parts)-1] {
		index := strings.Index(remaining, part)
		if index < 0 {
			return false
		}
		remaining = remaining[index+len(part):]
	}

	return strings.HasSuffix(remaining, last)
}
