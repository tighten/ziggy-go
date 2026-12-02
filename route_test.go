package ziggy_test

import (
	"slices"
	"testing"

	"go.laravel.com/web"

	"github.com/tighten/ziggy-go"
)

func get(uri string) ziggy.Route {
	return ziggy.Translate(web.Route{Name: "x", URI: uri, Methods: []string{"GET", "HEAD"}})
}

func TestTranslate(t *testing.T) {
	tests := []struct {
		name  string
		route web.Route
		want  ziggy.Route
	}{
		{
			name:  "the leading slash is stripped",
			route: web.Route{URI: "/users/{user}", Methods: []string{"GET", "HEAD"}},
			want:  ziggy.Route{URI: "users/{user}", Methods: []string{"GET", "HEAD"}, Parameters: []string{"user"}},
		},
		{
			name:  "the root route is a slash",
			route: web.Route{URI: "/", Methods: []string{"GET", "HEAD"}},
			want:  ziggy.Route{URI: "/", Methods: []string{"GET", "HEAD"}},
		},
		{
			name:  "optional parameters pass through",
			route: web.Route{URI: "/archive/{year?}/{month?}", Methods: []string{"GET"}},
			want:  ziggy.Route{URI: "archive/{year?}/{month?}", Methods: []string{"GET"}, Parameters: []string{"year", "month"}},
		},
		{
			name:  "keys become bindings",
			route: web.Route{URI: "/blog/{post:slug}/{comment}", Methods: []string{"GET"}},
			want: ziggy.Route{
				URI:        "blog/{post}/{comment}",
				Methods:    []string{"GET"},
				Parameters: []string{"post", "comment"},
				Bindings:   []ziggy.Pair{{Key: "post", Value: "slug"}},
			},
		},
		{
			name:  "optional bound parameters keep their question mark",
			route: web.Route{URI: "/blog/{post:slug?}", Methods: []string{"GET"}},
			want: ziggy.Route{
				URI:        "blog/{post?}",
				Methods:    []string{"GET"},
				Parameters: []string{"post"},
				Bindings:   []ziggy.Pair{{Key: "post", Value: "slug"}},
			},
		},
		{
			name:  "wildcards match slashes",
			route: web.Route{URI: "/files/{path...}", Methods: []string{"GET"}},
			want: ziggy.Route{
				URI:        "files/{path}",
				Methods:    []string{"GET"},
				Wheres:     []ziggy.Pair{{Key: "path", Value: ".*"}},
				Parameters: []string{"path"},
			},
		},
		{
			name:  "domain parameters come first",
			route: web.Route{URI: "/users/{user}", Domain: "{account}.example.com", Methods: []string{"GET"}},
			want: ziggy.Route{
				URI:        "users/{user}",
				Methods:    []string{"GET"},
				Domain:     "{account}.example.com",
				Parameters: []string{"account", "user"},
			},
		},
		{
			name:  "a route for every method lists PHP's methods",
			route: web.Route{URI: "/webhooks", Methods: nil},
			want:  ziggy.Route{URI: "webhooks", Methods: []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := ziggy.Translate(test.route)

			if got.URI != test.want.URI ||
				!slices.Equal(got.Methods, test.want.Methods) ||
				!slices.Equal(got.Wheres, test.want.Wheres) ||
				got.Domain != test.want.Domain ||
				!slices.Equal(got.Parameters, test.want.Parameters) ||
				!slices.Equal(got.Bindings, test.want.Bindings) {
				t.Errorf("got %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestTranslateKeepsTheName(t *testing.T) {
	if got := get("/").Name; got != "x" {
		t.Errorf("got %q, want x", got)
	}
}
