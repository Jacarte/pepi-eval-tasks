package acceptance

import (
	"strings"
	"testing"

	"leanconfig/config"
)

func parse(t *testing.T, src string) *config.Config {
	t.Helper()
	c, err := config.Parse(strings.NewReader(src))
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}
	return c
}

func TestM1ParseBasics(t *testing.T) {
	src := "# a comment\n\n   # indented comment\n  name = demo  \nempty=\nkeep=1\nkeep=2\nurl=http://x?a=b\n\t\tspaced\t=\tv\t\n"
	c := parse(t, src)
	if got := c.String("name", "x"); got != "demo" {
		t.Errorf("name = %q, want %q", got, "demo")
	}
	if got := c.String("empty", "x"); got != "" {
		t.Errorf("empty = %q, want empty string (present)", got)
	}
	if got := c.String("keep", "x"); got != "2" {
		t.Errorf("keep = %q, want last value %q", got, "2")
	}
	if got := c.String("url", "x"); got != "http://x?a=b" {
		t.Errorf("url = %q, want %q", got, "http://x?a=b")
	}
	if got := c.String("spaced", "x"); got != "v" {
		t.Errorf("spaced = %q, want %q", got, "v")
	}
	if got := c.String("nope", "dflt"); got != "dflt" {
		t.Errorf("missing key = %q, want default", got)
	}
}

func TestM1EmptyInput(t *testing.T) {
	c := parse(t, "")
	if got := c.String("anything", "d"); got != "d" {
		t.Errorf("String on empty config = %q, want default", got)
	}
}

func TestM2Int(t *testing.T) {
	c := parse(t, "port=8080\nneg=-3\nplus=+5\nbad=12x\nblank=\n")
	if n, err := c.Int("port", 0); err != nil || n != 8080 {
		t.Errorf("port = %d, %v; want 8080", n, err)
	}
	if n, err := c.Int("neg", 0); err != nil || n != -3 {
		t.Errorf("neg = %d, %v; want -3", n, err)
	}
	if n, err := c.Int("plus", 0); err != nil || n != 5 {
		t.Errorf("plus = %d, %v; want 5", n, err)
	}
	if n, err := c.Int("missing", 7); err != nil || n != 7 {
		t.Errorf("missing = %d, %v; want default 7 and nil error", n, err)
	}
	if _, err := c.Int("bad", 0); err == nil {
		t.Error("bad integer returned nil error")
	}
	if _, err := c.Int("blank", 0); err == nil {
		t.Error("empty value returned nil error for Int")
	}
}

func TestM3Bool(t *testing.T) {
	c := parse(t, "on=true\noff=0\nflag=T\nupper=TRUE\nyes=yes\nmaybe=maybe\n")
	cases := []struct {
		key  string
		def  bool
		want bool
	}{
		{"on", false, true},
		{"off", true, false},
		{"flag", false, true},
		{"upper", false, true},
		{"missing", true, true},
		{"missing", false, false},
	}
	for _, tc := range cases {
		got, err := c.Bool(tc.key, tc.def)
		if err != nil || got != tc.want {
			t.Errorf("Bool(%q, %v) = %v, %v; want %v", tc.key, tc.def, got, err, tc.want)
		}
	}
	for _, key := range []string{"yes", "maybe"} {
		if _, err := c.Bool(key, false); err == nil {
			t.Errorf("Bool(%q) returned nil error for a value strconv.ParseBool rejects", key)
		}
	}
}

func TestM4ParseErrorsNameLine(t *testing.T) {
	_, err := config.Parse(strings.NewReader("a=1\nnoequals\n"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("missing '=' on line 2: error = %v, want one containing \"line 2\"", err)
	}
	_, err = config.Parse(strings.NewReader("# c\n\n=value\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("empty key on line 3: error = %v, want one containing \"line 3\"", err)
	}
	_, err = config.Parse(strings.NewReader("# c\n\nbad line\n"))
	if err == nil || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("comment and blank lines must count: error = %v, want \"line 3\"", err)
	}
	if _, err := config.Parse(strings.NewReader("ok=1\n# fine\n")); err != nil {
		t.Errorf("valid input returned error: %v", err)
	}
}
