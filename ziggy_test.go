package ziggy_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	laravel "go.laravel.com"

	"github.com/tighten/ziggy-go"
)

func TestTheGeneratedFilesMatchTheirGoldenFiles(t *testing.T) {
	dir := t.TempDir()

	newApp(t).CommandArgs([]string{"ziggy:generate", "--types", filepath.Join(dir, "ziggy.js")}).AssertSuccessful()

	assertGolden(t, "ziggy.js", read(t, filepath.Join(dir, "ziggy.js")))
	assertGolden(t, "ziggy.d.ts", read(t, filepath.Join(dir, "ziggy.d.ts")))
}

func TestJSONPrintsTheConfig(t *testing.T) {
	result := newApp(t).Command("ziggy:generate --json").AssertSuccessful()

	assertGolden(t, "ziggy.json", result.Stdout)
}

func TestRoutesWithoutNamesAreLeftOut(t *testing.T) {
	result := newApp(t).Command("ziggy:generate --json").AssertSuccessful()

	for _, uri := range []string{`"articles"`, `"api\/version"`, `"uri":"{fallback}"`, `broadcasting`} {
		if strings.Contains(result.Stdout, uri) {
			t.Errorf("the config includes the unnamed route %s", uri)
		}
	}
}

func TestTheURLFlagReplacesAppURL(t *testing.T) {
	newApp(t).Command("ziggy:generate --json --url=https://example.com:8443/").
		AssertSuccessful().
		AssertOutputContains(`{"url":"https:\/\/example.com:8443","port":8443,`)
}

func TestTypesOnlyWritesOnlyTheDeclarations(t *testing.T) {
	dir := t.TempDir()

	newApp(t).CommandArgs([]string{"ziggy:generate", dir, "--types-only"}).AssertSuccessful()

	if _, err := os.Stat(filepath.Join(dir, "ziggy.js")); !os.IsNotExist(err) {
		t.Errorf("ziggy.js was written: %v", err)
	}
	read(t, filepath.Join(dir, "ziggy.d.ts"))
}

func TestTheConfiguredOutputPathAndTypes(t *testing.T) {
	dir := t.TempDir()

	newApp(t, ziggy.OutputPath(filepath.Join(dir, "routes.ts")), ziggy.Types()).
		Command("ziggy:generate").AssertSuccessful()

	read(t, filepath.Join(dir, "routes.js"))
	read(t, filepath.Join(dir, "routes.d.ts"))
}

func TestFilters(t *testing.T) {
	tests := []struct {
		name    string
		options []ziggy.Option
		args    string
		want    []string
		wantNot []string
	}{
		{
			name:    "only",
			options: []ziggy.Option{ziggy.Only("posts.*", "!posts.update")},
			want:    []string{`"posts.index"`, `"posts.show"`},
			wantNot: []string{`"posts.update"`, `"welcome.show"`},
		},
		{
			name:    "except",
			options: []ziggy.Option{ziggy.Except("admin.*", "api.*")},
			want:    []string{`"posts.index"`},
			wantNot: []string{`"admin.users.index"`, `"api.users.index"`},
		},
		{
			name:    "a group replaces except",
			options: []ziggy.Option{ziggy.Except("admin.*"), ziggy.Group("admin", "admin.*")},
			args:    " --group=admin",
			want:    []string{`"admin.users.index"`},
			wantNot: []string{`"posts.index"`},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			result := newApp(t, test.options...).Command("ziggy:generate --json" + test.args).AssertSuccessful()

			for _, name := range test.want {
				result.AssertOutputContains(name)
			}
			for _, name := range test.wantNot {
				if strings.Contains(result.Stdout, name) {
					t.Errorf("the config includes %s", name)
				}
			}
		})
	}
}

func TestAnUnknownGroupFails(t *testing.T) {
	newApp(t).Command("ziggy:generate --json --group=missing").
		AssertFailed().
		AssertErrorOutputContains(`there is no group named "missing"`)
}

func TestOnlyAndExceptTogetherStopTheApplication(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Packages: []laravel.Package{ziggy.New(ziggy.Only("posts.*"), ziggy.Except("admin.*"))},
	})

	if err == nil || !strings.Contains(err.Error(), ziggy.ErrOnlyAndExcept.Error()) {
		t.Fatalf("got %v, want %v", err, ziggy.ErrOnlyAndExcept)
	}
}
