package main

import (
	"encoding/json"
	"errors"
	"io"
	"math"
	"net"
	"net/http"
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
	client := &http.Client{
		Timeout:       3 * time.Second,
		Transport:     &http.Transport{Proxy: nil, MaxIdleConns: 1},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	go func() {
		defer client.CloseIdleConnections()
		tick := time.NewTicker(feedInterval)
		defer tick.Stop()
		for {
			if v, err := fetchTemp(client, address, key); err == nil {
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

func fetchTemp(client *http.Client, address, key string) (float64, error) {
	resp, err := client.Get(address)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, errors.New(resp.Status)
	}
	var fields map[string]json.RawMessage
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&fields); err != nil {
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
