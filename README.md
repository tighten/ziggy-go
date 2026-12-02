# Ziggy for Laravel Go

[![CI](https://github.com/tighten/ziggy-go/actions/workflows/ci.yml/badge.svg)](https://github.com/tighten/ziggy-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/tighten/ziggy-go.svg)](https://pkg.go.dev/github.com/tighten/ziggy-go)

Use your [Laravel for Go](https://pkg.go.dev/go.laravel.com) routes in JavaScript with
[Ziggy](https://github.com/tighten/ziggy).

This package reads your application's named routes and generates the config object that the
[`ziggy-js`](https://www.npmjs.com/package/ziggy-js) npm package already understands, so your
frontend gets the same `route()` helper Laravel PHP developers know.

```ts
route('posts.show', { post: 1 }); // 'http://localhost/posts/1'
```

## Installation

```bash
go get github.com/tighten/ziggy-go
npm install ziggy-js
```

Install the package in `bootstrap/app.go`:

```go
import "github.com/tighten/ziggy-go"

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{ziggy.New()},
		// ...
	}
}
```

Then generate your routes file:

```bash
go run . ziggy:generate           # writes resources/js/ziggy.js
go run . ziggy:generate --types   # also writes resources/js/ziggy.d.ts
```

Re-run the command whenever your routes change, for example from a Vite plugin or a
`//go:generate` line of your own.

### Formatting

The generated files aren't formatted for your project, so tell your formatter to skip them. In the
Laravel starter kit, add them to `fmt.ignorePatterns` in `vite.config.ts`, or `npm run check` will
fail:

```ts
fmt: {
    // ...
    ignorePatterns: ['**/*.md', 'resources/views/**', 'resources/js/ziggy.*'],
},
```

## Route names

Ziggy includes every route you've named, exactly as you named it:

```go
route.Get("/posts/{post}", posts.Show).Name("posts.show")

admin := route.Prefix("/admin").Name("admin.")
admin.Get("/users", users.Index).Name("users.index") // "admin.users.index"
```

Routes without a name are left out. Laravel's own named routes, such as `storage.local` and
`storage.public` for your storage disks, are included, as they are in PHP Ziggy. Laravel for Go
registers them as fallbacks, so their parameter is `fallback` rather than PHP's `path`, which
matches what `urls.Route` takes on the server:

```ts
route('storage.public', { fallback: 'avatars/1.png' }); // 'http://localhost/storage/avatars/1.png'
```

Leave them out with `ziggy.Except("storage.*")` if your frontend doesn't link to files.

## Usage

Pass the generated config to `route()`:

```ts
import { route } from 'ziggy-js';
import { Ziggy } from './ziggy';

route('posts.index', undefined, undefined, Ziggy);          // 'http://localhost/posts'
route('posts.show', { post: 1 }, undefined, Ziggy);         // 'http://localhost/posts/1'
route('posts.index', { page: 2 }, undefined, Ziggy);        // 'http://localhost/posts?page=2'
route('files.show', { path: 'a/b.txt' }, undefined, Ziggy); // 'http://localhost/files/a/b.txt'
```

To avoid passing `Ziggy` every time, make a `route()` bound to it in a module of your own, and
import `route` from there:

```ts
// resources/js/routes.ts
import { useRoute } from 'ziggy-js';
import { Ziggy } from './ziggy';

export const route = useRoute(Ziggy);
```

(Despite its name, `useRoute` isn't a React hook and works anywhere.)

### The application URL

`ziggy.js` contains the URL from `APP_URL` at the moment you ran `ziggy:generate`, so a file
generated on your machine builds absolute URLs like `http://localhost:8000/posts`. There are three
ways to get the right URL in production.

**With Inertia, share the running application's URL** (recommended). It's correct in every
environment, in the browser and during server-side rendering. Add it to your shared props in
`bootstrap/app.go`:

```go
func share(r *web.Request) (inertia.Props, error) {
	return inertia.Props{
		// ...
		"appUrl": config.From(r).App.URL,
	}, nil
}
```

Then use it in a hook of your own, in place of `useRoute`:

```ts
// resources/js/routes.ts
import { usePage } from '@inertiajs/react'; // or '@inertiajs/vue3'
import { useRoute } from 'ziggy-js';
import { Ziggy } from './ziggy';

export function useAppRoute() {
    const { appUrl } = usePage<{ appUrl: string }>().props;
    const port = new URL(appUrl).port;

    return useRoute({ ...Ziggy, url: appUrl, port: port ? Number(port) : null });
}
```

```tsx
const route = useAppRoute();

<a href={route('posts.show', post)}>{post.title}</a>
```

**Generate the file for the environment you deploy to**, for example in your build step:

```bash
go run . ziggy:generate --url=https://example.com
```

**Without Inertia, take the URL from the browser:**

```ts
// resources/js/routes.ts
import { useRoute } from 'ziggy-js';
import { Ziggy } from './ziggy';

// Keep the generated URL wherever there's no `window`, such as server-side rendering.
export const route = useRoute(
    typeof window === 'undefined'
        ? Ziggy
        : {
              ...Ziggy,
              url: window.location.origin,
              port: window.location.port ? Number(window.location.port) : null,
          },
);
```

Relative URLs never contain the host: `route('posts.index', undefined, false)` is `/posts`.

Everything else in the [`ziggy-js` documentation](https://github.com/tighten/ziggy#usage) works
the same: `route().current()`, `route().has()`, `route().params`, and so on.

### Route model binding

A parameter with a field, such as `/blog/{post:slug}`, is generated with its binding, so you may
pass the model itself:

```ts
route('posts.show', post); // 'http://localhost/blog/hello-world', from post.slug
```

Other model parameters fall back to the object's `id` property, which is the default route key.

### Wildcards

A wildcard parameter, such as `/files/{path...}`, keeps its slashes:

```ts
route('files.show', { path: 'docs/2026/report.pdf' }); // 'http://localhost/files/docs/2026/report.pdf'
```

### React

Ziggy includes a `useRoute()` hook:

```tsx
import { useRoute } from 'ziggy-js';
import { Ziggy } from './ziggy';

export default function PostLink({ post }) {
    const route = useRoute(Ziggy);

    return <a href={route('posts.show', post)}>{post.title}</a>;
}
```

### Vue

Ziggy includes a Vue plugin that makes `route()` available in your components:

```ts
import { createApp } from 'vue';
import { ZiggyVue } from 'ziggy-js';
import { Ziggy } from './ziggy';
import App from './App.vue';

createApp(App).use(ZiggyVue, Ziggy).mount('#app');
```

```vue
<a :href="route('posts.show', post)">{{ post.title }}</a>
```

With Inertia, install the plugin in `createInertiaApp`'s `setup`:

```ts
setup({ el, App, props, plugin }) {
    createApp({ render: () => h(App, props) })
        .use(plugin)
        .use(ZiggyVue, Ziggy)
        .mount(el);
},
```

### TypeScript

If you use TypeScript, generate with `--types`. `go run . ziggy:generate --types` writes
`ziggy.d.ts` next to `ziggy.js`. It types the `Ziggy` export, so `import { Ziggy } from './ziggy'`
type-checks without `allowJs`, and it gives `route()` autocompletion for your route names and
parameters. To make unknown route names a type error, opt in to strict route names:

```ts
declare module 'ziggy-js' {
    interface TypeConfig {
        strictRouteNames: true;
    }
}
```

## The `ziggy:generate` command

```bash
go run . ziggy:generate [path] [flags]
```

| Option | Description |
| --- | --- |
| `path` | Where to write the file. Default: `resources/js/ziggy.js`. A directory gets `ziggy.js`. |
| `--types` | Also write TypeScript declarations next to the file (`ziggy.d.ts`). |
| `--types-only` | Write only the TypeScript declarations. |
| `--url <url>` | Use this URL instead of `APP_URL`. |
| `--group <name>` | Include only the routes of a configured group. |
| `--json` | Print the config as JSON instead of writing files. |

## Filtering routes

Choose which routes the frontend sees with name patterns, where `*` matches anything. Set either
`Only` or `Except`, not both:

```go
ziggy.New(ziggy.Except("admin.*", "debug.*"))
```

```go
ziggy.New(ziggy.Only("posts.*", "users.show", "!posts.destroy"))
```

In `Only`, a pattern starting with `!` excludes the routes it matches.

Groups are named sets of patterns. Generate one with `--group`:

```go
ziggy.New(
	ziggy.Group("admin", "admin.*", "users.*"),
	ziggy.Group("author", "posts.*"),
)
```

```bash
go run . ziggy:generate resources/js/ziggy-admin.js --group=admin
```

## Configuration

| Option | Default | Description |
| --- | --- | --- |
| `Only(..)` / `Except(..)` | none | Name patterns to include or exclude. |
| `Group(name, ..)` | none | A named set of patterns for `--group`. |
| `OutputPath(..)` | `resources/js/ziggy.js` | The default output path, relative to the application. |
| `Types()` | off | Always write TypeScript declarations. |

## Differences from PHP Ziggy

The generated `ziggy.js` and `ziggy.d.ts` match PHP Ziggy's, except:

- `wheres` only has `.*` for wildcard parameters. Laravel for Go's route constraints, such as
  `routing.Number`, are Go functions, so their patterns can't be exported. This only affects
  `route().current()`, which may match a route whose constraint the URL would fail.
- `bindings` is generated only for parameters with an explicit field, such as `{post:slug}`.
- Slashes aren't escaped as `\/`, which linters flag as useless escapes.
- `ziggy.d.ts` ends with `export declare const Ziggy: import('ziggy-js').Config;` instead of
  `export {};`, so `import { Ziggy } from './ziggy'` type-checks.
- With no routes, `routes` is `{}`. PHP Ziggy writes `[]`, which makes `interface RouteList []`
  invalid TypeScript.
- `--group` with an unknown group is an error, and setting both `Only` and `Except` stops the
  application from starting. PHP Ziggy silently falls back to all routes.
- There's no `@routes` directive; import the generated file instead.

## Testing

```bash
go test ./...                              # Go unit and integration tests
cd tests/js && npm install && npm test     # ziggy-js and tsc against the generated golden files
tests/e2e/run.sh                           # a fresh application module, end to end
```

Regenerate the golden files with `go test -update ./...` and `UPDATE=1 tests/e2e/run.sh`.

## License

MIT. See [LICENSE](LICENSE).
