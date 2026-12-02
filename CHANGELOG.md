# Changelog

## 0.1.1 - 2026-12-02

- Slashes in the generated files are no longer escaped as `\/`, so the starter kit's linter
  (`no-useless-escape`, with warnings denied) passes on `ziggy.js`.
- README: how to keep your formatter off the generated files, and how to call the `storage.local`
  and `storage.public` routes, whose parameter is `fallback`.

## 0.1.0 - 2026-12-02

- Initial release: `ziggy:generate` writes `ziggy.js` (and `ziggy.d.ts` with `--types`) from a
  Laravel for Go application's named routes, for use with the `ziggy-js` npm package.
- `Only`, `Except`, and `Group` filters.
