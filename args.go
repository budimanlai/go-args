// Package goargs parses command line arguments of the form
// `command key=value --key=value`.
package goargs

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Args holds the parsed command line.
//
// Rules (see CHANGELOG.md for the differences from v0.0.2):
//   - An argument is a `key=value` pair when it contains '=' and the text before
//     the first '=' (surrounding spaces and leading dashes removed) is a valid
//     key: letters, digits, '_', '.' and '-'. The value is everything after the
//     first '=', unchanged. If a key is repeated, the last one wins.
//   - Any other argument that is a plain word (letters, digits, '_', ':', '-',
//     not starting with '-') is a command. The last one wins, because go-cli
//     appends the real command after the forwarded arguments.
//   - A flag without '=' (`--version`, `-v`, `--help`, `-h`) is used as the
//     command (its name without the dashes) only when there is no plain word
//     command, so `app --version` still reaches go-cli's `version` command.
//   - Everything else (paths, URLs, free text) is ignored, but still returned
//     by GetRawArgs.
//
// Args is not safe for concurrent use: do not call Parse/ParseArgs while
// another goroutine reads it. Reading after parsing is safe.
type Args struct {
	ScriptName string
	Command    string
	val        map[string]string
	rawArgs    []string
}

func NewArgs() *Args {
	return &Args{}
}

// Parse parses os.Args. It is the same as ParseArgs(os.Args).
func (a *Args) Parse() {
	a.ParseArgs(os.Args)
}

// ParseArgs parses argv, where argv[0] is the program name. Any previous
// state is discarded, so it is safe to call more than once. An empty argv is
// allowed and yields an empty result.
func (a *Args) ParseArgs(argv []string) {
	a.val = make(map[string]string)
	a.rawArgs = nil
	a.Command = ""
	a.ScriptName = ""

	if len(argv) == 0 {
		return
	}
	a.ScriptName = filepath.Base(argv[0])

	flagCommand := ""
	for _, obj := range argv[1:] {
		a.rawArgs = append(a.rawArgs, obj)

		if key, value, ok := splitKeyValue(obj); ok {
			a.val[key] = value
		} else if isCommand(obj) {
			a.Command = obj
		} else if name, ok := flagName(obj); ok {
			flagCommand = name
		}
	}
	if a.Command == "" {
		a.Command = flagCommand
	}
}

// flagName returns the name of a flag without '=' such as `--version` or
// `-v`, without the dashes.
func flagName(s string) (string, bool) {
	name := strings.TrimLeft(s, "-")
	if len(s)-len(name) > 2 || name == "" || name[0] == '-' || !isCommand(name) {
		return "", false
	}
	return name, true
}

// splitKeyValue splits "key=value" at the first '='.
func splitKeyValue(s string) (key, value string, ok bool) {
	i := strings.IndexByte(s, '=')
	if i < 0 {
		return "", "", false
	}
	key = strings.TrimLeft(strings.TrimSpace(s[:i]), "-")
	if key == "" {
		return "", "", false
	}
	for j := 0; j < len(key); j++ {
		c := key[j]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '_' || c == '.' || c == '-') {
			return "", "", false
		}
	}
	return key, s[i+1:], true
}

// isCommand reports whether s is a plain word usable as a command name.
func isCommand(s string) bool {
	if s == "" || s[0] == '-' {
		return false
	}
	for j := 0; j < len(s); j++ {
		c := s[j]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' ||
			c == '_' || c == ':' || c == '-') {
			return false
		}
	}
	return true
}

// GetRawArgs returns a copy of the arguments after the program name.
func (a *Args) GetRawArgs() []string {
	if a.rawArgs == nil {
		return nil
	}
	return append([]string(nil), a.rawArgs...)
}

// Lookup returns the value of a property and whether it was given.
// An empty value (`key=`) is reported as given.
func (a *Args) Lookup(name string) (string, bool) {
	val, ok := a.val[name]
	return val, ok
}

func (a *Args) GetString(name string) string {
	return a.GetStringOr(name, "")
}

// Read string property or return defValue if property is not exists or empty
func (a *Args) GetStringOr(name string, defValue string) string {
	if val, ok := a.val[name]; ok && val != "" {
		return val
	}
	return defValue
}

// Read integer property. If property is not exists, empty or not a valid
// integer will return 0. Use LookupInt to detect invalid values.
func (a *Args) GetInt(name string) int {
	return a.GetIntOr(name, 0)
}

// Read integer property or return defValue if property is not exists, empty,
// not a valid integer or out of range. Use LookupInt to detect invalid values.
func (a *Args) GetIntOr(name string, defValue int) int {
	r, ok, err := a.LookupInt(name)
	if !ok || err != nil {
		return defValue
	}
	return r
}

// LookupInt reads an integer property. found is false when the property was
// not given; err is the *strconv.NumError when it was given but is empty, not
// a number or out of range (the returned int is 0 then).
func (a *Args) LookupInt(name string) (n int, found bool, err error) {
	val, ok := a.val[name]
	if !ok {
		return 0, false, nil
	}
	n, err = strconv.Atoi(strings.TrimSpace(val))
	if err != nil {
		return 0, true, err
	}
	return n, true, nil
}
