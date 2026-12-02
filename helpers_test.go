package ziggy_test

import (
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/tighten/ziggy-go"
)

var update = flag.Bool("update", false, "rewrite the golden files in testdata")

// newApp returns an application with Ziggy installed and routes covering every
// case that ziggy-js reads.
func newApp(t testing.TB, options ...ziggy.Option) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{ziggy.New(options...)},
		Routes: laravel.Routes{
			Web: webRoutes,
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/users", ok).Name("api.users.index")
				route.Get("/version", ok)
			},
		},
	}, laraveltest.Env(map[string]string{"APP_URL": "http://ziggy.test"}))
}

func webRoutes(route *routing.Router, _ *config.Config) {
	route.Get("/", ok).Name("welcome.show")

	route.Get("/posts", ok).Name("posts.index")
	route.Get("/articles", ok)
	route.Get("/blog/{post:slug}", ok).Name("posts.show")
	route.Match([]string{http.MethodPut, http.MethodPatch}, "/posts/{post}", ok).Name("posts.update")
	route.Get("/posts/{post}/comments/{comment}", ok).Name("posts.comments.show")
	route.Get("/files/{path...}", ok).Name("files.show")
	route.Get("/archive/{year?}/{month?}", ok).Name("archive.show")
	route.Match([]string{http.MethodGet, http.MethodPost}, "/search", ok).Name("search.show")
	route.Any("/webhooks/stripe", ok).Name("webhooks.stripe")
	route.Get("/orders/{order}", ok).Where("order", routing.Number).Name("orders.show")

	route.Prefix("/admin").Name("admin.").Group(func(route *routing.Router) {
		route.Get("/users", ok).Name("users.index")
	})
	route.Domain("{account}.example.com").Group(func(route *routing.Router) {
		route.Get("/users/{user}", ok).Name("users.show")
	})
	route.Inertia("/pricing", "Pricing").Name("pricing")

	route.Fallback(ok)
}

func ok(*web.Request) *web.Response {
	return web.Text("ok")
}

// assertGolden compares actual with the file in testdata, or rewrites the file
// when the tests run with -update.
func assertGolden(t *testing.T, name, actual string) {
	t.Helper()

	path := filepath.Join("testdata", name)
	if *update {
		if err := os.WriteFile(path, []byte(actual), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}

	expected, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("can't read %s: %v (run go test -update to create it)", path, err)
	}
	if actual != string(expected) {
		t.Errorf("%s differs from its golden file:\n got: %s\nwant: %s", name, actual, expected)
	}
}

// read returns a file's contents, failing the test if it can't be read.
func read(t *testing.T, path string) string {
	t.Helper()

	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	return string(contents)
}
