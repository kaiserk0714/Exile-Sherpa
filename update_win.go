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

// 자동 업데이트: 깃허브 저장소의 최신 릴리스가 지금 버전보다 높으면 exe를 받아 자기 자신과 바꾸고 다시 켬
const updateRepo = "kaiserk0714/POE_Trade_Overlay"

// a가 b보다 높은 버전인지 ("0.52" > "0.51", "1.0" > "0.99")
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

// 새 버전으로 바꾸고 다시 켰으면 true (지금 프로그램은 끝내야 함)
func selfUpdate() bool {
	exe, err := os.Executable()
	if err != nil {
		return false
	}
	os.Remove(exe + ".old") // 지난번 업데이트 때 남긴 옛 파일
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
	if res.StatusCode != 200 { // 릴리스가 아직 없으면 404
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
		if strings.HasSuffix(strings.ToLower(a.Name), ".exe") && strings.HasPrefix(a.URL, "https://github.com/"+updateRepo+"/") {
			url, size = a.URL, a.Size
			break
		}
	}
	if url == "" {
		logf("update: release %s has no exe", latest)
		return false
	}
	// 이미 이 릴리스로 바꿔 봤는데도 버전이 그대로면(릴리스에 옛 exe가 첨부된 경우) 다시 묻지 않음
	tried := exe + ".update-tried"
	if b, err := os.ReadFile(tried); err == nil && strings.TrimSpace(string(b)) == latest {
		logf("update: release %s was already installed but this exe is %s; the attached exe is older than its tag", latest, version)
		return false
	}
	// 받기 전에 물어봄: 아니요를 누르면 지금 버전으로 그대로 켬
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
	// 받은 파일이 온전한 exe인지: 크기가 릴리스에 적힌 것과 같고 exe 머리(MZ)로 시작해야 함
	if err != nil || r2.StatusCode != 200 || len(data) < 1<<20 || (size > 0 && int64(len(data)) != size) || data[0] != 'M' || data[1] != 'Z' {
		logf("update download: bad file (status %d, %d bytes, err %v)", r2.StatusCode, len(data), err)
		return false
	}
	if os.WriteFile(exe+".new", data, 0755) != nil {
		return false
	}
	// 실행 중인 exe는 지울 수는 없어도 이름은 바꿀 수 있음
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
		return false // 새 파일은 자리에 있으니 다음에 켜면 새 버전
	}
	return true
}
