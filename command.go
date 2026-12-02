package ziggy

import (
	"cmp"
	"context"
	"flag"
	"os"
	"path/filepath"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/console"
)

// generate is the ziggy:generate command.
type generate struct {
	ziggy *Ziggy

	types     bool
	typesOnly bool
	url       string
	group     string
	json      bool
}

func (*generate) Name() string { return "ziggy:generate" }

func (*generate) Description() string {
	return "Generate a JavaScript file containing Ziggy's routes and configuration"
}

func (*generate) Arguments() []laravel.Argument {
	return []laravel.Argument{{
		Name:        "path",
		Description: "Path to the generated JavaScript file (default: " + DefaultOutputPath + ")",
	}}
}

func (g *generate) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&g.types, "types", false, "Also generate TypeScript declarations next to the JavaScript file")
	flags.BoolVar(&g.typesOnly, "types-only", false, "Generate only the TypeScript declarations")
	flags.StringVar(&g.url, "url", "", "The application URL, instead of APP_URL")
	flags.StringVar(&g.group, "group", "", "Only include the routes of this configured group")
	flags.BoolVar(&g.json, "json", false, "Print the config as JSON instead of writing files")
}

func (g *generate) Run(ctx context.Context, c *console.Console) error {
	cfg := config.From(ctx)
	generated, err := g.ziggy.Generate(g.ziggy.routes(), cmp.Or(g.url, cfg.App.URL), g.group)
	if err != nil {
		return err
	}

	if g.json {
		c.Line(generated.JSON())
		return nil
	}

	path := g.ziggy.outputPath
	if len(c.Args) > 0 {
		path = c.Args[0]
	}
	js, types := outputPaths(cfg.App.BasePath, path)

	if !g.typesOnly {
		if err := write(js, generated.JS()); err != nil {
			return err
		}
		c.Successf("Wrote %s", display(cfg.App.BasePath, js))
	}
	if g.types || g.typesOnly || g.ziggy.types {
		if err := write(types, generated.Types()); err != nil {
			return err
		}
		c.Successf("Wrote %s", display(cfg.App.BasePath, types))
	}

	return nil
}

// outputPaths returns the JavaScript and declaration paths for an output path,
// as PHP Ziggy chooses them: a directory gets ziggy.js and ziggy.d.ts, and a
// file's extension is replaced.
func outputPaths(base, path string) (js, types string) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(base, path)
	}
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		path = filepath.Join(path, "ziggy")
	}
	for _, extension := range []string{".d.ts", ".ts", ".js"} {
		if stem, ok := strings.CutSuffix(path, extension); ok {
			path = stem
			break
		}
	}

	return path + ".js", path + ".d.ts"
}

// display returns path relative to the application's base path when it's
// inside it.
func display(base, path string) string {
	if relative, err := filepath.Rel(base, path); err == nil && !strings.HasPrefix(relative, "..") {
		return relative
	}

	return path
}

func write(path, contents string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}

	return os.WriteFile(path, []byte(contents), 0o644)
}
