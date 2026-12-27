package main

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestTempFeed(t *testing.T) {
	body := ""
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, body) }))
	defer s.Close()
	for _, c := range []struct {
		body string
		want float64 // 0 means an error
	}{{`{"cpuTemperature":56.6,"x":[1]}`, 56.6}, {`{"cpuTemperature":null}`, 0}, {`{}`, 0}, {`{"cpuTemperature":-267}`, 0}, {`oops`, 0}} {
		body = c.body
		if v, err := fetchTemp(s.Client(), s.URL, "cpuTemperature"); v != c.want || (err == nil) != (c.want != 0) {
			t.Errorf("%s: got %v, %v", c.body, v, err)
		}
	}
	now := time.Now()
	f := &tempFeed{value: 50, at: now}
	if f.read(now) != 50 || !math.IsNaN(f.read(now.Add(2*feedMaxAge))) {
		t.Error("old values must expire")
	}
	for u, ok := range map[string]bool{"http://127.0.0.1:9124/metrics": true, "http://[::1]:1/": true, "http://example.com/": false, "file:///c:/x": false, "http://localhost.example.com/": false} {
		if (validateFeedURL(u) == nil) != ok {
			t.Errorf("%s: want valid=%v", u, ok)
		}
	}
}
