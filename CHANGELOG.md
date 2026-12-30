# Changelog

## v0.0.3 (unreleased)

Parsing is now done per argument (no regex over the joined string). The result
is identical to v0.0.2 for every form used by go-cli and go-api-common
(`run`, `start`, `stop`, `webhook`, `port=8080`, `--port=5000`,
`--host=0.0.0.0`, ...); see `compat_test.go`. API is source compatible.

### Fixed (behaviour changes only for abnormal input)
- `key=value` was matched anywhere in an argument: `https://x/?token=evil` or a
  second line of a multi-line argument overwrote `token`. Now the key must be
  the whole text before the first `=`.
- Keys with `-` collided (`auth-token=a`, `api-token=b` both became `token`).
  Now the key is kept whole (`auth-token`). Leading dashes are still removed.
- `GetStringOr` returned `""` for `key=`; it now returns the default, as
  documented (same as `GetIntOr`).
- Command was cut to its first word (`start-server` -> `start`) and was
  overwritten by flags/paths (`--verbose` -> `verbose`, `/etc/a.conf` -> `etc`).
  Now the command is the whole plain word; flags, paths and other text are
  ignored. The last plain word still wins (go-cli relies on this).
- Values were silently truncated at ` #`, ` //`, newline and trailing spaces.
  Values are now kept exactly as given.
- `Parse` panicked when `os.Args` was empty.
- Calling `Parse` again kept the old `Command` and appended to `GetRawArgs`.
- `GetRawArgs` returns a copy.

### Added
- `ParseArgs(argv []string)`; `Parse()` calls it with `os.Args`.
- `Lookup(name)` and `LookupInt(name)` to tell "not given" from "invalid or
  overflowing" (`GetInt`/`GetIntOr` keep their fallback behaviour, now documented).
- Unit tests; `tests/main.go` moved to `examples/basic/main.go`.
