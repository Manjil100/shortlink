package main

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
)

// Link is one short code and where it points.
type Link struct {
	Code      string     `json:"code"`
	URL       string     `json:"url"`
	Created   time.Time  `json:"created"`
	Clicks    int        `json:"clicks"`
	LastClick *time.Time `json:"last_click,omitempty"`
}

var (
	ErrBadURL    = errors.New("url must start with http:// or https:// and include a host")
	ErrBadCode   = errors.New("code must be 3 to 32 letters, numbers, dashes or underscores")
	ErrCodeTaken = errors.New("that code is already in use")
	ErrNotFound  = errors.New("no link with that code")

	codePattern = regexp.MustCompile(`^[A-Za-z0-9_-]{3,32}$`)
	reserved    = map[string]bool{"api": true, "health": true, "favicon.ico": true}
)

const alphabet = "abcdefghijkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789" // no 0/O or 1/l/I

// Store keeps links in memory and saves them to a JSON file after each change.
type Store struct {
	mu    sync.Mutex
	path  string
	links map[string]*Link
	now   func() time.Time
}

func OpenStore(path string) (*Store, error) {
	s := &Store{path: path, links: map[string]*Link{}, now: time.Now}
	if path == "" {
		return s, nil
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	var list []*Link
	if err := json.Unmarshal(data, &list); err != nil {
		return nil, err
	}
	for _, l := range list {
		s.links[l.Code] = l
	}
	return s, nil
}

func checkURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return "", ErrBadURL
	}
	return u.String(), nil
}

func randomCode(n int) (string, error) {
	b := make([]byte, n)
	for i := range b {
		idx, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			return "", err
		}
		b[i] = alphabet[idx.Int64()]
	}
	return string(b), nil
}

// Create makes a new short link. With no custom code, shortening the same URL
// twice gives back the link that already exists.
func (s *Store) Create(rawURL, code string) (Link, bool, error) {
	target, err := checkURL(rawURL)
	if err != nil {
		return Link{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if code == "" {
		for _, l := range s.links {
			if l.URL == target {
				return *l, false, nil
			}
		}
		for {
			if code, err = randomCode(6); err != nil {
				return Link{}, false, err
			}
			if s.links[code] == nil && !reserved[strings.ToLower(code)] {
				break
			}
		}
	} else {
		if !codePattern.MatchString(code) || reserved[strings.ToLower(code)] {
			return Link{}, false, ErrBadCode
		}
		if s.links[code] != nil {
			return Link{}, false, ErrCodeTaken
		}
	}

	l := &Link{Code: code, URL: target, Created: s.now().UTC().Truncate(time.Second)}
	s.links[code] = l
	if err := s.saveLocked(); err != nil {
		delete(s.links, code)
		return Link{}, false, err
	}
	return *l, true, nil
}

func (s *Store) Get(code string) (Link, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.links[code]
	if l == nil {
		return Link{}, ErrNotFound
	}
	return *l, nil
}

// Visit counts a click and returns where to send the visitor.
func (s *Store) Visit(code string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	l := s.links[code]
	if l == nil {
		return "", ErrNotFound
	}
	now := s.now().UTC().Truncate(time.Second)
	l.Clicks++
	l.LastClick = &now
	return l.URL, s.saveLocked()
}

func (s *Store) Delete(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.links[code] == nil {
		return ErrNotFound
	}
	delete(s.links, code)
	return s.saveLocked()
}

// List returns every link, most clicked first.
func (s *Store) List() []Link {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Link, 0, len(s.links))
	for _, l := range s.links {
		out = append(out, *l)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Clicks != out[j].Clicks {
			return out[i].Clicks > out[j].Clicks
		}
		return out[i].Code < out[j].Code
	})
	return out
}

// saveLocked writes to a temporary file and renames it, so a crash never
// leaves half a file. The caller must hold s.mu.
func (s *Store) saveLocked() error {
	if s.path == "" {
		return nil
	}
	list := make([]*Link, 0, len(s.links))
	for _, l := range s.links {
		list = append(list, l)
	}
	sort.Slice(list, func(i, j int) bool { return list[i].Code < list[j].Code })
	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, append(data, '\n'), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}
