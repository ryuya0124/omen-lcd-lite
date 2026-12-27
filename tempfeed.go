package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/url"
	"sync"
	"time"
)

const (
	feedInterval = 10 * time.Second
	feedMaxAge   = time.Minute
)

// tempFeed reads the CPU temperature from a monitoring program on this PC that
// serves JSON over HTTP. It has its own goroutine, so a slow answer never
// delays a picture.
type tempFeed struct {
	quit  chan struct{}
	mu    sync.Mutex
	value float64
	at    time.Time
}

func validateFeedURL(s string) error {
	u, err := url.Parse(s)
	if err != nil || u.Scheme != "http" {
		return errors.New("cpu-temp-url must be an http URL")
	}
	if ip := net.ParseIP(u.Hostname()); ip == nil || !ip.IsLoopback() {
		return errors.New("cpu-temp-url must use a loopback address such as 127.0.0.1")
	}
	return nil
}

func newTempFeed(address, key string) *tempFeed {
	f := &tempFeed{quit: make(chan struct{})}
	go func() {
		tick := time.NewTicker(feedInterval)
		defer tick.Stop()
		for {
			if v, err := fetchTemp(address, key); err == nil {
				f.mu.Lock()
				f.value, f.at = v, time.Now()
				f.mu.Unlock()
			}
			select {
			case <-f.quit:
				return
			case <-tick.C:
			}
		}
	}()
	return f
}

// httpGet speaks just enough HTTP/1.0 for a page on this PC. Linking net/http
// would nearly double the memory use of this program.
func httpGet(address string) ([]byte, error) {
	u, err := url.Parse(address)
	if err != nil {
		return nil, err
	}
	port := u.Port()
	if port == "" {
		port = "80"
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(u.Hostname(), port), time.Second)
	if err != nil {
		return nil, err
	}
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := fmt.Fprintf(conn, "GET %s HTTP/1.0\r\nHost: %s\r\nAccept: application/json\r\n\r\n", u.RequestURI(), u.Host); err != nil {
		return nil, err
	}
	b, err := io.ReadAll(io.LimitReader(conn, 4<<20))
	if err != nil {
		return nil, err
	}
	head, body, ok := bytes.Cut(b, []byte("\r\n\r\n"))
	if status := bytes.Fields(head); !ok || len(status) < 2 || string(status[1]) != "200" {
		return nil, errors.New("unexpected HTTP answer")
	}
	return body, nil
}

func fetchTemp(address, key string) (float64, error) {
	body, err := httpGet(address)
	if err != nil {
		return 0, err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(body, &fields); err != nil {
		return 0, err
	}
	var v float64
	if err := json.Unmarshal(fields[key], &v); err != nil {
		return 0, err
	}
	if v <= 0 || v > 125 {
		return 0, errors.New("temperature out of range")
	}
	return v, nil
}

// read returns NaN when there is no recent value.
func (f *tempFeed) read(now time.Time) float64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.at.IsZero() || now.Sub(f.at) > feedMaxAge {
		return math.NaN()
	}
	return f.value
}

func (f *tempFeed) close() { close(f.quit) }
