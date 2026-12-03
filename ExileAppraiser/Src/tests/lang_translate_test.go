package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestTranslateAll(t *testing.T) {
	cfg.Server = 1
	defer func() { cfg.Server = 0 }()
	lit := regexp.MustCompile("\"((?:[^\"\\\\]|\\\\.)*)\"")
	skip := regexp.MustCompile(`→|카오스로|눌러서 가격 받기|일째 안 팔림 ▶|"개\)"|regexp\.|Contains\(|HasPrefix\(|HasSuffix\(|TrimPrefix\(|TrimSuffix\(|case "|== "|!= "|catTable|enClass|enRarity|enInfluence|enHead|enTier|trWords|rule\(|propEn|logf\(|맑은 고딕|influenceKo|Index\(|ln = "|\{"[가-힣 ]+", "[a-z.]+"\}|kindOf|hTag|Pos = |propInt\(|it\.Base|"시신"|Rarity`)
	bad := 0
	all, _ := filepath.Glob("*.go")
	for _, f := range all {
		if strings.HasSuffix(f, "_test.go") || strings.Contains(f, "i18n") || strings.HasPrefix(f, "lang_") || strings.HasPrefix(f, "en") || strings.Contains(f, "english") || strings.Contains(f, "launcher") || strings.Contains(f, "update") {
			continue
		}
		b, _ := os.ReadFile(f)
		for n, ln := range strings.Split(string(b), "\n") {
			code := ln
			if i := strings.Index(code, "//"); i >= 0 && strings.Count(code[:i], "\"")%2 == 0 {
				code = code[:i]
			}
			if skip.MatchString(code) {
				continue
			}
			for _, m := range lit.FindAllStringSubmatch(code, -1) {
				s := m[1]
				if !hangul.MatchString(s) {
					continue
				}
				s = strings.NewReplacer("%d", "7", "%s", "7", "%g", "7", "%%", "%", `\r\n`, " ", `\n`, "\n").Replace(s)
				if out := tr(s); hangul.MatchString(out) {
					bad++
					t.Logf("%s:%d: %q -> %q", f, n+1, s, out)
				}
			}
		}
	}
	if bad > 0 {
		t.Fatalf("%d strings left untranslated", bad)
	}
}

func TestTranslateSamples(t *testing.T) {
	cfg.Server = 1
	defer func() { cfg.Server = 0 }()
	for _, s := range []string{
		"갑옷 · 희귀 · 아이템 레벨 86", "약 1.6 디바인 (275 카오스 = 1 디바인 + 103 카오스)", " 빨리 팔려면 약 90 카오스", "느긋하게 약 1.2 디바인",
		" 기준: 7개 중 6개 이상 일치 17건의 등록가 · 내 것이 옵션이 더 맞아 더 받을 수 있음", "7개 중 6개 이상 일치 · 하가", "받은 매물 2건 중 1~2번째",
		"⚠ 매물 1 ·", "60 카오스 (주의)", "⚠ 9일 전 등록 · 가격 주의", "즉시 구입 · 상점 등록 4,132 골드", "접두 1", "[접두 분열] 99% increased Evasion and Energy Shield",
		"146건", "6개 이상", "4개 모두", "검색 범위: 상점 등록 매물만 (바로 구입 가능, 창고 등록 제외) · 등록 1일 이내", "검색 여유: 앞으로 5분 안에 12번",
		"1 카오스 이하 · 팔기 어려움", " ※ 옵션 6개 맞는 매물이 60 카오스에 9일째 안 팔림 · 예상가보다 낮게 봐야 함", "끌어 둔 자리 기억 (처음엔 마우스 옆)",
		"버전 0.49 · 글로벌 영어판 거래소 (pathofexile.com)\r\n게임: PathOfExile.exe\r\n거래소 상태: 연결됨 · 리그: Covens\r\n환율: 1 디바인 = 169 카오스",
		"생명력 합계 85 (검색 68 이상)", "내 수치의 80% 이상", "0.5 카오스 (1 카오스로 2개)", " 들고 있는 12개", "검 · 희귀 · 아이템 레벨 84",
	} {
		out := tr(s)
		t.Logf("%s\n      => %s", s, out)
		if hangul.MatchString(out) {
			t.Errorf("left: %s", out)
		}
	}
}
