package main

import (
	"errors"
	"path/filepath"
	"testing"
	"time"
)

func TestCreateValidatesURLsAndCodes(t *testing.T) {
	s, _ := OpenStore("")
	for _, bad := range []string{"", "example.com", "ftp://example.com/file", "https://"} {
		if _, _, err := s.Create(bad, ""); !errors.Is(err, ErrBadURL) {
			t.Errorf("Create(%q) error = %v, want ErrBadURL", bad, err)
		}
	}
	for _, bad := range []string{"ab", "has space", "api", "../x"} {
		if _, _, err := s.Create("https://example.com", bad); !errors.Is(err, ErrBadCode) {
			t.Errorf("code %q error = %v, want ErrBadCode", bad, err)
		}
	}
}

func TestSameURLGivesSameLink(t *testing.T) {
	s, _ := OpenStore("")
	a, created, err := s.Create("https://toiohomai.ac.nz", "")
	if err != nil || !created || len(a.Code) != 6 {
		t.Fatalf("first create = %+v, %v, %v", a, created, err)
	}
	b, created, _ := s.Create("https://toiohomai.ac.nz", "")
	if created || b.Code != a.Code {
		t.Fatalf("second create made a new link: %+v", b)
	}
	if _, _, err := s.Create("https://example.com", a.Code); !errors.Is(err, ErrCodeTaken) {
		t.Fatalf("reusing a code: %v", err)
	}
}

func TestVisitsAreCountedAndSaved(t *testing.T) {
	path := filepath.Join(t.TempDir(), "links.json")
	s, _ := OpenStore(path)
	fixed := time.Date(2026, 12, 15, 6, 0, 0, 0, time.UTC)
	s.now = func() time.Time { return fixed }
	s.Create("https://github.com/Manjil100", "ghub")
	s.Visit("ghub")
	s.Visit("ghub")

	again, err := OpenStore(path)
	if err != nil {
		t.Fatal(err)
	}
	l, err := again.Get("ghub")
	if err != nil || l.Clicks != 2 || !l.LastClick.Equal(fixed) {
		t.Fatalf("reloaded link = %+v, %v", l, err)
	}
	if err := again.Delete("ghub"); err != nil {
		t.Fatal(err)
	}
	if _, err := again.Visit("ghub"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("visit after delete: %v", err)
	}
}

func TestListPutsMostClickedFirst(t *testing.T) {
	s, _ := OpenStore("")
	s.Create("https://a.example", "aaa")
	s.Create("https://b.example", "bbb")
	s.Visit("bbb")
	if list := s.List(); list[0].Code != "bbb" || list[1].Code != "aaa" {
		t.Fatalf("order = %s, %s", list[0].Code, list[1].Code)
	}
}
