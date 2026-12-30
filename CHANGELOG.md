# Changelog

## v0.0.3 (unreleased)

Parsing is now done per argument (no regex over the joined string). The result
is identical to v0.0.2 for every form used by go-cli and go-api-common
(`run`, `start`, `stop`, `webhook`, `auto_renew`, `port=8080`, `--port=5000`,
`--host=0.0.0.0`, `date=`, `dry_run=1`, and the `--version`, `-v`, `--help`,
`-h` flags, ...); see `compat_test.go` (`TestCompatWithV002`). Differences for
abnormal input are listed below and covered by `TestIntentionalDifferences`.
API is source compatible. `Args` is not safe for concurrent use while parsing.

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
  ignored. The last plain word still wins (go-cli relies on this). A flag
  without `=` (`--version`, `-v`, `-h`) is the command only when no plain word
  is given, so `app --version` keeps working; `app run --verbose` is `run`
  (v0.0.2: `verbose`). A word with `.` (`.`, `..`, `app.conf`) is not a command.
- Arguments that only matched by accident in v0.0.2 are now ignored: `a b=c`,
  `a/b=c`, `$x=1`, `key:x=1` (were keys `b`/`x`), `[a]=1`, `user@host`,
  `\u00e9=1` (were commands `a`/`user`/`1`). `=x`, `-` and `--` are ignored.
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
