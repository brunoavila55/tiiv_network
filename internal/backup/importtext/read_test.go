package importtext

import (
	"errors"
	"testing"
)

func TestNormalize(t *testing.T) {
	for _, tc := range []struct {
		name, in, want string
		err            error
	}{
		{"a.txt", "\ufeffolá\r\n\r\n  keep\r", "olá\n\n  keep\n", nil},
		{"b.cfg", "a\xe7\xe3o", "ação", nil},
		{"c.txt", "\x1b[1;31mtest\x1b[0m---- More ----\b\b   \x1b[42Dnext", "testnext", nil},
		{"d.txt", "---- More ----\x1b[42D    \x1b[42Dset x", "set x", nil},
		{"a.txt", "---- More ----\n", "", Empty},
		{"x.txt", "a\x00b", "", Binary},
		{"x.txt", "a\x81", "", Binary},
		{"a.BACKUP", "abc", "", MikroTik},
		{"a.txt", "\x88\xac\xa1\xb1", "", MikroTik},
		{"a.txt", "\xef\xa8\x91\x72", "", MikroTik},
		{"a.txt", "\xef\xa8\x91\x73", "", MikroTik},
	} {
		got, err := Normalize(tc.name, []byte(tc.in), 1024)
		if !errors.Is(err, tc.err) || got != tc.want {
			t.Errorf("%q: %q, %v", tc.name, got, err)
		}
	}
	if _, err := Normalize("x", []byte("abc"), 2); !errors.Is(err, TooLarge) {
		t.Fatal(err)
	}
}
