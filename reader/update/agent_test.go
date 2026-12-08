package update

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// Every request names the reader (UserAgent), unless it names itself: Wikimedia refuses Go's own name.
func TestUserAgent(t *testing.T) {
	var got string
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { got = r.UserAgent() }))
	defer s.Close()
	old := UserAgent
	defer func() { UserAgent = old }()
	UserAgent = "ShamsaInk/test (+https://github.com/ardeshirj/shamsaink)"
	res, err := Client.Get(s.URL)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if got != UserAgent {
		t.Errorf("User-Agent %q, want %q", got, UserAgent)
	}
	req, _ := http.NewRequest("GET", s.URL, nil)
	req.Header.Set("User-Agent", "its own")
	if res, err := Client.Do(req); err == nil {
		res.Body.Close()
	}
	if got != "its own" {
		t.Errorf("User-Agent %q, want the request's own", got)
	}
}
