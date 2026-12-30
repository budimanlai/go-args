package goargs

import (
	"errors"
	"os"
	"reflect"
	"strconv"
	"testing"
)

func parse(argv ...string) *Args {
	a := NewArgs()
	a.ParseArgs(append([]string{"/usr/bin/app"}, argv...))
	return a
}

func TestScriptName(t *testing.T) {
	if got := parse().ScriptName; got != "app" {
		t.Fatalf("ScriptName = %q", got)
	}
}

func TestParseUsesOsArgs(t *testing.T) {
	old := os.Args
	defer func() { os.Args = old }()
	os.Args = []string{"x", "run", "port=1"}
	a := NewArgs()
	a.Parse()
	if a.Command != "run" || a.GetInt("port") != 1 {
		t.Fatalf("got %q %d", a.Command, a.GetInt("port"))
	}
}

// T1: key=value must not be matched inside other arguments.
func TestNoKeyInjection(t *testing.T) {
	a := parse("start", "token=legit", "https://example.com/?token=evil")
	if got := a.GetString("token"); got != "legit" {
		t.Fatalf("token = %q", got)
	}
	a = parse("token=legit", "hello world\ntoken=evil")
	if got := a.GetString("token"); got != "legit" {
		t.Fatalf("multiline token = %q", got)
	}
}

func TestHyphenKeysDoNotCollide(t *testing.T) {
	a := parse("auth-token=secret", "api-token=public")
	if a.GetString("auth-token") != "secret" || a.GetString("api-token") != "public" || a.GetString("token") != "" {
		t.Fatalf("val = %v", a.val)
	}
}

func TestDashPrefix(t *testing.T) {
	a := parse("--port=1", "-host=h")
	if a.GetInt("port") != 1 || a.GetString("host") != "h" {
		t.Fatalf("val = %v", a.val)
	}
}

// T2
func TestGetStringOrEmpty(t *testing.T) {
	a := parse("token=", "other=x")
	if got := a.GetStringOr("token", "def"); got != "def" {
		t.Fatalf("empty: %q", got)
	}
	if got := a.GetStringOr("missing", "def"); got != "def" {
		t.Fatalf("missing: %q", got)
	}
	if got := a.GetStringOr("other", "def"); got != "x" {
		t.Fatalf("set: %q", got)
	}
	if v, ok := a.Lookup("token"); !ok || v != "" {
		t.Fatalf("Lookup = %q %v", v, ok)
	}
}

// T3
func TestCommand(t *testing.T) {
	cases := []struct {
		argv []string
		want string
	}{
		{[]string{"start-server"}, "start-server"},
		{[]string{"db:migrate"}, "db:migrate"},
		{[]string{"start-server", "--verbose"}, "start-server"},
		{[]string{"deploy", "/etc/app.conf"}, "deploy"},
		{[]string{"deploy", "-v", "token=x"}, "deploy"},
		{[]string{"--verbose"}, "verbose"}, // a flag is used only when no plain word
		{[]string{"a b"}, ""},
		{[]string{"port=1"}, ""},
		// last plain word wins: go-cli relies on this.
		{[]string{"start", "extra", "run"}, "run"},
	}
	for _, c := range cases {
		if got := parse(c.argv...).Command; got != c.want {
			t.Errorf("%v: Command = %q, want %q", c.argv, got, c.want)
		}
	}
}

// S1
func TestEmptyArgv(t *testing.T) {
	for _, argv := range [][]string{nil, {}} {
		a := NewArgs()
		a.ParseArgs(argv)
		if a.ScriptName != "" || a.Command != "" || a.GetRawArgs() != nil || a.GetString("x") != "" {
			t.Fatalf("not empty: %+v", a)
		}
	}
	old := os.Args
	defer func() { os.Args = old }()
	os.Args = nil
	NewArgs().Parse()
}

// S2
func TestValuesKeptVerbatim(t *testing.T) {
	cases := map[string]string{
		"token=abc #123":      "abc #123",
		"token=abc //def":     "abc //def",
		"token=line1\nline2":  "line1\nline2",
		"token=abc   ":        "abc   ",
		"token=a=b=c":         "a=b=c",
		"token=http://x/?a=b": "http://x/?a=b",
	}
	for in, want := range cases {
		if got := parse(in).GetString("token"); got != want {
			t.Errorf("%q: got %q, want %q", in, got, want)
		}
	}
}

// S3
func TestParseTwiceResetsState(t *testing.T) {
	a := NewArgs()
	a.ParseArgs([]string{"app", "run", "port=1"})
	a.ParseArgs([]string{"app2", "x=1"})
	if a.Command != "" || a.ScriptName != "app2" || a.GetInt("port") != 0 || a.GetInt("x") != 1 {
		t.Fatalf("stale state: %+v", a)
	}
	if !reflect.DeepEqual(a.GetRawArgs(), []string{"x=1"}) {
		t.Fatalf("raw = %v", a.GetRawArgs())
	}
}

func TestGetRawArgsIsCopy(t *testing.T) {
	a := parse("run", "port=1")
	a.GetRawArgs()[0] = "changed"
	if a.GetRawArgs()[0] != "run" {
		t.Fatal("internal state modified")
	}
}

func TestBeforeParse(t *testing.T) {
	a := NewArgs()
	if a.GetString("x") != "" || a.GetInt("x") != 0 || a.GetRawArgs() != nil {
		t.Fatal("unexpected values")
	}
}

// R1
func TestInt(t *testing.T) {
	a := parse("port=8080", "neg=-5", "bad=808o", "big=99999999999999999999999", "empty=", "sp= 7")
	if a.GetInt("port") != 8080 || a.GetInt("neg") != -5 || a.GetInt("sp") != 7 {
		t.Fatal("valid ints")
	}
	for _, k := range []string{"bad", "big", "empty", "missing"} {
		if a.GetInt(k) != 0 || a.GetIntOr(k, 443) != 443 {
			t.Errorf("%s: fallback expected", k)
		}
	}
	if n, found, err := a.LookupInt("port"); n != 8080 || !found || err != nil {
		t.Fatalf("port: %d %v %v", n, found, err)
	}
	if _, found, err := a.LookupInt("missing"); found || err != nil {
		t.Fatalf("missing: %v %v", found, err)
	}
	if _, found, err := a.LookupInt("bad"); !found || !errors.Is(err, strconv.ErrSyntax) {
		t.Fatalf("bad: %v %v", found, err)
	}
	if _, found, err := a.LookupInt("big"); !found || !errors.Is(err, strconv.ErrRange) {
		t.Fatalf("big: %v %v", found, err)
	}
	if _, found, err := a.LookupInt("empty"); !found || err == nil {
		t.Fatalf("empty: %v %v", found, err)
	}
}

func TestRepeatedKeyLastWins(t *testing.T) {
	if got := parse("port=1", "port=2").GetInt("port"); got != 2 {
		t.Fatal(got)
	}
}
