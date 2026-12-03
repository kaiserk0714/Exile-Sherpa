//go:build windows

package main

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unsafe"
)

const updateRepo = "kaiserk0714/Exile-Sherpa"

var updateOwner = strings.SplitN(updateRepo, "/", 2)[0]

func newer(a, b string) bool {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		x, y := 0, 0
		if i < len(pa) {
			x, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(pb[i])
		}
		if x != y {
			return x > y
		}
	}
	return false
}

func selfUpdate() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	os.Remove(exe + ".old")
	os.Remove(exe + ".new")
	cl := &http.Client{Timeout: 5 * time.Second}
	req, _ := http.NewRequest("GET", "https://api.github.com/repos/"+updateRepo+"/releases/latest", nil)
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := cl.Do(req)
	if err != nil {
		logf("update: %v", err)
		return false
	}
	body, _ := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	res.Body.Close()
	if res.StatusCode != 200 {
		logf("update: HTTP %d", res.StatusCode)
		return false
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
			Size int64  `json:"size"`
		} `json:"assets"`
	}
	if json.Unmarshal(body, &rel) != nil {
		return false
	}
	latest := strings.TrimLeft(strings.TrimSpace(rel.Tag), "vV_-. ")
	if !newer(latest, version) {
		logf("update: up to date (%s, latest %s)", version, latest)
		return false
	}
	url, size := "", int64(0)
	for _, a := range rel.Assets {

		if strings.HasSuffix(strings.ToLower(a.Name), ".exe") && strings.HasPrefix(a.URL, "https://github.com/"+updateOwner+"/") {
			url, size = a.URL, a.Size
			break
		}
	}
	if url == "" {
		logf("update: release %s has no exe", latest)
		return false
	}

	tried := exe + ".update-tried"
	if b, err := os.ReadFile(tried); err == nil && strings.TrimSpace(string(b)) == latest {
		logf("update: release %s was already installed but this exe is %s; the attached exe is older than its tag", latest, version)
		return false
	}

	if msgBox("새 버전 "+latest+"이 있습니다. (지금 버전 "+version+")\n지금 업데이트할까요?", 0x04|0x20) != 6 {
		logf("update: %s available, skipped by user", latest)
		return false
	}
	logf("update: %s -> %s", version, latest)
	dl := &http.Client{Timeout: 90 * time.Second}
	req, _ = http.NewRequest("GET", url, nil)
	req.Header.Set("User-Agent", ua)
	r2, err := dl.Do(req)
	if err != nil {
		logf("update download: %v", err)
		return false
	}
	data, err := io.ReadAll(io.LimitReader(r2.Body, 200<<20))
	r2.Body.Close()

	if err != nil || r2.StatusCode != 200 || len(data) < 1<<20 || (size > 0 && int64(len(data)) != size) || data[0] != 'M' || data[1] != 'Z' {
		logf("update download: bad file (status %d, %d bytes, err %v)", r2.StatusCode, len(data), err)
		return false
	}
	if os.WriteFile(exe+".new", data, 0755) != nil {
		return false
	}

	if err := os.Rename(exe, exe+".old"); err != nil {
		logf("update rename: %v", err)
		os.Remove(exe + ".new")
		return false
	}
	if err := os.Rename(exe+".new", exe); err != nil {
		logf("update place: %v", err)
		os.Rename(exe+".old", exe)
		return false
	}
	os.WriteFile(tried, []byte(latest), 0644)
	r, _, _ := shell32.NewProc("ShellExecuteW").Call(0, uintptr(unsafe.Pointer(u16("open"))), uintptr(unsafe.Pointer(u16(exe))), 0, 0, 1)
	if r <= 32 {
		logf("update relaunch failed: %d", r)
		return false
	}
	return true
}
