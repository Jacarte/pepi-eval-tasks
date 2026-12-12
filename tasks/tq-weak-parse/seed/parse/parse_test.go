package parse

import (
	"fmt"
	"testing"
	"time"
)

func TestParseDurationNonNegative(t *testing.T) {
	d, err := ParseDuration("1h30m")
	if err != nil {
		t.Fatal(err)
	}
	if d < 0 {
		t.Fatalf("ParseDuration = %v", d)
	}
}

func TestParseDurationMillis(t *testing.T) {
	d, _ := ParseDuration("250ms")
	if d < 0 {
		t.Fatal(d)
	}
}

func TestParseSizeMB(t *testing.T) {
	_, err := ParseSize("3MB")
	if err != nil {
		t.Fatal(err)
	}
}

func ExampleParseSize() {
	n, _ := ParseSize("4KB")
	fmt.Println(n)
}

func TestParseSizeRoundTrip(t *testing.T) {
	first, err := ParseSize("1GiB")
	if err != nil {
		t.Fatal(err)
	}
	second, _ := ParseSize("1GiB")
	if first != second {
		t.Fatalf("ParseSize = %d, then %d", first, second)
	}
}

func TestParseDurationTable(t *testing.T) {
	cases := []struct {
		in      string
		want    time.Duration
		wantErr bool
	}{
		{"250ms", 250 * time.Millisecond, false},
		{"90s", 90 * time.Second, false},
		{"1h30m", 90 * time.Minute, false},
	}
	for _, c := range cases {
		if _, err := ParseDuration(c.in); err != nil {
			t.Errorf("ParseDuration(%q): %v", c.in, err)
		}
	}
}

func TestParseSizeKiB(t *testing.T) {
	if n, err := ParseSize("4KiB"); err != nil || n != 4096 {
		t.Fatalf("ParseSize(4KiB) = %d, %v", n, err)
	}
}

func TestParseSizeCases(t *testing.T) {
	cases := []struct {
		in   string
		want int64
	}{
		{"512", 512},
		{"512B", 512},
		{"4KB", 4000},
		{"10MiB", 10 << 20},
		{"2GB", 2000000000},
	}
	for _, c := range cases {
		checkSize(t, c.in, c.want)
	}
}

func checkSize(t *testing.T, in string, want int64) {
	t.Helper()
	got, err := ParseSize(in)
	if err != nil || got != want {
		t.Fatalf("ParseSize(%q) = %d, %v, want %d", in, got, err, want)
	}
}
