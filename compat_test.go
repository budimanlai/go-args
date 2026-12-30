package goargs

import (
	"reflect"
	"regexp"
	"testing"
)

// legacyParse is the v0.0.2 parser, kept as the reference for compatibility.
func legacyParse(ar []string) (command string, val map[string]string) {
	regexLine := regexp.MustCompile(`(?m)(?Ui)\s*([a-z0-9_.]+)\s*=\s*(.*)(\s+(?:#|/{2,}).*|)\s*$`)
	regexCommand := regexp.MustCompile(`\w+`)
	val = map[string]string{}
	for _, obj := range ar[1:] {
		if m := regexLine.FindStringSubmatch(obj); len(m) > 0 {
			val[m[1]] = m[2]
		} else if m := regexCommand.FindStringSubmatch(obj); len(m) > 0 {
			command = m[0]
		}
	}
	return
}

// Argument forms used by go-cli (README, tests, daemonArgs) and go-api-common
// (scripts/run_*.sh, supervisor.sh, cmd/*).
var realWorld = [][]string{
	{"app"},
	{"app", "run"},
	{"app", "start"},
	{"app", "stop"},
	{"app", "mulai"},
	{"app", "webhook"},
	{"app", "run", "--port=5000"},
	{"app", "run", "--port=8081", "--host=0.0.0.0"},
	{"app", "webhook", "--port=8083"},
	{"app", "port=8080", "start"},
	{"app", "port=8080", "run"},
	{"app", "mulai", "port=8080", "--host=0.0.0.0"},
	{"app", "port=8080", "--host=0.0.0.0", "run"},
	{"app", "port=8080", "run", "run"},
	{"app", "foo", "run"},
	{"app", "--config=/etc/app.conf", "run"},
	{"app", "run", "-port=1"},
	{"app", "tls=0", "token=abc.def_1", "run"},
	{"app", "Port=80", "run"},
	{"app", "port=", "run"},
	{"app", "port = 8080", "run"},
	{"app", "url=http://x/y?a=b", "run"},
	{"app", "run", "key=a=b"},
	{"app", "run", "port=1", "port=2"},
}

func TestCompatWithV002(t *testing.T) {
	for _, argv := range realWorld {
		argv := argv
		t.Run(joinArgs(argv), func(t *testing.T) {
			wantCmd, wantVal := legacyParse(argv)
			a := NewArgs()
			a.ParseArgs(argv)
			if a.Command != wantCmd {
				t.Errorf("Command = %q, want %q", a.Command, wantCmd)
			}
			if !reflect.DeepEqual(a.val, wantVal) {
				t.Errorf("val = %v, want %v", a.val, wantVal)
			}
			if a.ScriptName != "app" {
				t.Errorf("ScriptName = %q", a.ScriptName)
			}
			if !reflect.DeepEqual(a.GetRawArgs(), nilIfEmpty(argv[1:])) {
				t.Errorf("raw = %v", a.GetRawArgs())
			}
		})
	}
}

func joinArgs(a []string) string {
	s := ""
	for _, x := range a {
		s += x + " "
	}
	return s
}

func nilIfEmpty(s []string) []string {
	if len(s) == 0 {
		return nil
	}
	return s
}
