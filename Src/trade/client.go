package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
)

var secRe = regexp.MustCompile(`(\d+)\s*(?:초|\\ucd08|seconds)`)

type httpErr struct {
	Status int
	Body   string
}

func (e *httpErr) Error() string { return fmt.Sprintf("HTTP %d", e.Status) }

func doReq(method, u string, body []byte, lim *limiter) ([]byte, error) {
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequest(method, u, rd)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if lim != nil {
		lim.hit()
	}
	res, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	if lim != nil {
		lim.observe(res.Header)
	}
	if res.StatusCode == 429 && lim != nil {
		sec, _ := strconv.Atoi(res.Header.Get("Retry-After"))
		if m := secRe.FindStringSubmatch(string(b)); sec <= 0 && m != nil {
			sec, _ = strconv.Atoi(m[1])
		}
		if sec <= 0 {
			sec = 60
		}
		lim.block(sec)
	}
	if res.StatusCode != 200 {
		s := string(b)
		if len(s) > 300 {
			s = s[:300]
		}
		logf("%s %s -> %d %s", method, u, res.StatusCode, s)
		return nil, &httpErr{res.StatusCode, s}
	}
	return b, nil
}
