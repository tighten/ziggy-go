// Package ziggy lets you use your Laravel Go routes in JavaScript with Ziggy.
//
// It reads your application's named routes and writes the config object that
// the ziggy-js npm package reads, so route('posts.show', { post: 1 }) works in
// your frontend. Install it as a package:
//
//	laravel.Options{
//		Packages: []laravel.Package{ziggy.New()},
//	}
//
// Then run `go run . ziggy:generate` to write resources/js/ziggy.js.
package ziggy

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

// DefaultOutputPath is where ziggy:generate writes, relative to the
// application's base path.
const DefaultOutputPath = "resources/js/ziggy.js"

// Ziggy is the Laravel package that adds the ziggy:generate command. Create it
// with [New].
type Ziggy struct {
	only       []string
	except     []string
	groups     map[string][]string
	outputPath string
	types      bool

	// router is the application's router, kept from Register so the command
	// can read the route table.
	router *routing.Router
}

// An Option configures [Ziggy].
type Option func(z *Ziggy)

// Only includes only the routes whose names match these patterns, in which *
// matches any text. A pattern starting with ! excludes the routes it matches.
// It can't be combined with [Except].
func Only(patterns ...string) Option {
	return func(z *Ziggy) { z.only = patterns }
}

// Except excludes the routes whose names match these patterns, in which *
// matches any text. It can't be combined with [Only].
func Except(patterns ...string) Option {
	return func(z *Ziggy) { z.except = patterns }
}

// Group defines a named set of patterns, which ziggy:generate --group=name
// includes in place of [Only] and [Except].
func Group(name string, patterns ...string) Option {
	return func(z *Ziggy) { z.groups[name] = patterns }
}

// OutputPath sets the path ziggy:generate writes to, relative to the
// application's base path. The default is [DefaultOutputPath].
func OutputPath(path string) Option {
	return func(z *Ziggy) { z.outputPath = path }
}

// Types makes ziggy:generate always write TypeScript declarations.
func Types() Option {
	return func(z *Ziggy) { z.types = true }
}

// New returns the package, configured with options.
func New(options ...Option) *Ziggy {
	z := &Ziggy{groups: map[string][]string{}, outputPath: DefaultOutputPath}
	for _, option := range options {
		option(z)
	}

	return z
}

// Register installs the package in an application.
func (z *Ziggy) Register(app *laravel.Registrar) error {
	if len(z.only) > 0 && len(z.except) > 0 {
		return ErrOnlyAndExcept
	}

	// Packages can't read the application's route table, but every group of
	// routes shares one table, so the router that bare routes are registered
	// on lists them all once the application has started.
	app.Bare(func(route *routing.Router, _ *config.Config) {
		z.router = route
	})
	app.Commands(&generate{ziggy: z})

	return nil
}

// Generate returns Ziggy's config for the application at url, with the routes
// of group, or with those that [Only] or [Except] select if group is "".
// Routes without a name are left out.
func (z *Ziggy) Generate(routes []web.Route, url, group string) (Config, error) {
	var translated []Route
	for _, route := range routes {
		if route.Name != "" {
			translated = append(translated, Translate(route))
		}
	}

	filtered, err := z.filter(translated, group)
	if err != nil {
		return Config{}, err
	}

	return NewConfig(url, filtered), nil
}

// routes returns the application's route table.
func (z *Ziggy) routes() []web.Route {
	if z.router == nil {
		return nil
	}

	return z.router.Routes()
}
