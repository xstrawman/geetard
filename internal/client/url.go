package client

import (
	"net/url"
	"strconv"
	"strings"
)

const (
	DefaultSearchHost = "https://tabs.utilibre.org"
	DefaultTabHost    = "https://tabs.utilibre.org"
)

// Public freetar instances. tabs.utilibre.org currently answers searches;
// freetar.habedieeh.re often says "Oops" and freetar.de is behind a
// Cloudflare challenge, so they are kept only as fallbacks.
var DefaultSearchHosts = []string{
	"https://tabs.utilibre.org",
	"https://freetar.habedieeh.re",
	"https://freetar.de",
}

var DefaultTabHosts = []string{
	"https://tabs.utilibre.org",
	"https://freetar.habedieeh.re",
	"https://freetar.de",
}

func TabPath(tabURL string) string {
	u, err := url.Parse(tabURL)
	path := tabURL
	if err == nil && u.Path != "" {
		path = u.Path
	}
	path = strings.TrimPrefix(path, "/tab/")
	path = strings.TrimPrefix(path, "tab/")
	return strings.TrimPrefix(path, "/")
}

func SearchURL(host, query string, page int) (string, error) {
	if err := rejectUG(host); err != nil {
		return "", err
	}
	u, err := url.Parse(strings.TrimRight(host, "/") + "/search")
	if err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("search_term", query)
	q.Set("page", strconv.Itoa(page))
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func TabURL(host, path string) (string, error) {
	if err := rejectUG(host); err != nil {
		return "", err
	}
	return strings.TrimRight(host, "/") + "/tab/" + TabPath(path), nil
}

func rejectUG(host string) error {
	if strings.Contains(strings.ToLower(host), "ultimate-guitar.com") {
		return errf("refusing ultimate-guitar.com")
	}
	return nil
}
