package ziggy_test

import (
	"strings"
	"testing"

	"go.laravel.com/web"

	"github.com/tighten/ziggy-go"
)

func TestJSONMatchesPHPZiggy(t *testing.T) {
	show := ziggy.Translate(web.Route{Name: "posts.show", URI: "/posts/{post:slug}", Methods: []string{"GET", "HEAD"}})
	index := ziggy.Translate(web.Route{Name: "posts.index", URI: "/posts", Methods: []string{"GET", "HEAD"}})

	got := ziggy.NewConfig("http://localhost/", []ziggy.Route{index, show}).JSON()

	want := `{"url":"http://localhost","port":null,"defaults":{},"routes":{"posts.index":{"uri":"posts","methods":["GET","HEAD"]},"posts.show":{"uri":"posts/{post}","methods":["GET","HEAD"],"parameters":["post"],"bindings":{"post":"slug"}}}}`
	if got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestKeysFollowPHPZiggysOrder(t *testing.T) {
	route := ziggy.Translate(web.Route{
		Name:    "files.show",
		URI:     "/files/{path...}",
		Domain:  "{team}.example.com",
		Methods: []string{"GET", "HEAD"},
	})

	got := ziggy.NewConfig("https://example.com", []ziggy.Route{route}).JSON()

	want := `{"uri":"files/{path}","methods":["GET","HEAD"],"wheres":{"path":".*"},"domain":"{team}.example.com","parameters":["team","path"]}`
	if !strings.Contains(got, want) {
		t.Errorf("got  %s\nwant it to contain %s", got, want)
	}
}

func TestThePortComesFromTheURL(t *testing.T) {
	tests := map[string]int{
		"http://localhost:8000":                8000,
		"http://localhost:8000/app":            8000,
		"https://user:secret@example.com:8443": 8443,
		"http://[::1]:3000":                    3000,
		"http://[::1]":                         0,
		"https://example.com":                  0,
	}

	for url, want := range tests {
		if got := ziggy.NewConfig(url, nil).Port; got != want {
			t.Errorf("the port of %s is %d, want %d", url, got, want)
		}
	}
}

func TestStringsAreEscapedLikePHPWithUnescapedSlashes(t *testing.T) {
	route := ziggy.Route{Name: "a/b \"c\" \\ \u00e9 \U0001F600\n", URI: "/"}

	got := ziggy.NewConfig("", []ziggy.Route{route}).JSON()

	want := "\"a/b \\\"c\\\" \\\\ \\u00e9 \\ud83d\\ude00\\n\":"
	if !strings.Contains(got, want) {
		t.Errorf("got  %s\nwant it to contain %s", got, want)
	}
}

func TestEmptyRoutesAreAnObject(t *testing.T) {
	config := ziggy.NewConfig("http://localhost", nil)

	if got := config.JSON(); !strings.HasSuffix(got, `"routes":{}}`) {
		t.Errorf("got %s", got)
	}
	if got := config.Types(); !strings.Contains(got, "interface RouteList {}") {
		t.Errorf("got %s", got)
	}
}
