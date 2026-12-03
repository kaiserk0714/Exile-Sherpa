package main

import (
	"regexp"
	"sort"
	"strings"
	"sync"
)

// 글로벌(영어) 서버를 고르면 화면 글자를 전부 영어로 바꿈.
// 글자는 한글로 만든 뒤 화면에 내보내기 직전에 tr()로 옮김: 먼저 틀이 있는 문장(정규식), 그다음 낱말.

type trRule struct {
	re *regexp.Regexp
	to string
}

func rule(p, to string) trRule { return trRule{regexp.MustCompile(p), to} }

var trRules = []trRule{
	rule(`(\d+)개 중 (\d+)개 이상 일치`, `$2+ of $1 mods match`),
	rule(`선택한 옵션 (\d+)개 모두 일치`, `all $1 selected mods match`),
	rule(`(\d+)개 중 (\d+)개 선택 · 눌러서 켜고 끔`, `$2 of $1 selected · click to toggle`),
	rule(`T1~T(\d) 자동 체크`, `Auto-tick T1–T$1`),
	rule(`(\d+)개 모두 일치`, `all $1 mods match`),
	rule(`(\d+)개 모두`, `All $1`),
	rule(`받은 매물 (\d+)건 중 (\d+)~(\d+)번째`, `showing $2-$3 of $1 fetched`),
	rule(`⚠ 매물 (\d+) ·`, `⚠ #$1 ·`),
	rule(`매물 (\d+) 귓말 문구 복사 \(게임 채팅창에 붙여넣기\)`, `Copy whisper for #$1 (paste into game chat)`),
	rule(`매물 (\d+) ·`, `#$1 ·`),
	rule(`(\d+)분 전 등록`, `listed $1 min ago`),
	rule(`(\d+)시간 전 등록`, `listed $1 h ago`),
	rule(`(\d+)일 전 등록`, `listed $1 d ago`),
	rule(`기준: (.+) (\d+)건의 등록가`, `Based on $2 listings ($1)`),
	rule(`다음 매물 보기 \(남은 (\d+)건 · (.+)\)`, `Next listings ($1 left · $2)`),
	rule(`※ 지나치게 싼 매물 (\d+)건\(최저 (.+?)\)은 낚시성으로 보고 뺌`, `※ $1 far-too-cheap listing(s) (lowest $2) ignored as bait`),
	rule(`※ 비슷하거나 더 좋은 매물이 (.+?)에 (\d+)일째 안 팔림`, `※ A similar or better item has sat unsold at $1 for $2 d`),
	rule(`※ 옵션 (\d+)개 맞는 매물이 (.+?)에 (\d+)일째 안 팔림 · 예상가보다 낮게 봐야 함`, `※ An item matching $1 mods has sat unsold at $2 for $3 d · expect less than the estimate`),
	rule(`매물 (.+) · 눌러서 가격 받기 ▶`, `$1 listings · click to fetch prices ▶`),
	rule(`최저 (.+) · 싼 (\d+)건 보기 ▶`, `lowest $1 · view cheapest $2 ▶`),
	rule(`(\S+ \S+)에 (\d+)일째 안 팔림 ▶`, `unsold at $1 for $2 d ▶`),
	rule(`기준: (.+) · 싼 (\d+)건`, `Based on the $2 cheapest ($1)`),
	rule(` · 싼 (\d+)건`, ` · cheapest $1`),
	rule(`1만 건 이상`, `10,000+`),
	rule(`([\d,]+)건`, `$1`),
	rule(`생명력 합계 ([\d.]+) \(검색 ([\d.]+) 이상\)`, `Total Life $1 (search ≥ $2)`),
	rule(`원소 저항 합계 ([\d.]+)% \(검색 ([\d.]+)% 이상\)`, `Total Elemental Resistance $1% (search ≥ $2%)`),
	rule(`카오스 저항 합계 ([\d.]+)% \(검색 ([\d.]+)% 이상\)`, `Total Chaos Resistance $1% (search ≥ $2%)`),
	rule(`수치는 (\d+)% 이상으로 검색`, `values searched at ≥ $1%`),
	rule(`내 수치의 (\d+)% 이상`, `≥ $1% of my values`),
	rule(`시신 레벨 (\d+) 이상 매물의 등록가 기준`, `Based on listings with corpse level ≥ $1`),
	rule(`시신 레벨 (\d+) 이상`, `Corpse level ≥ $1`),
	rule(`레벨 (\d+) 이상`, `Level ≥ $1`),
	rule(`퀄리티 (\d+) 이상`, `Quality ≥ $1`),
	rule(`(\d+)등급 지도`, `Tier $1 map`),
	rule(`(\d+)개 이상`, `$1+`),
	rule(`요청 제한 때문에 (\d+)초 기다리는 중…`, `Rate limit: waiting $1 s…`),
	rule(`요청 제한: (\d+)분 (\d+)초 뒤에 다시 검색할 수 있습니다\. \(브라우저의 거래소 검색도 같은 한도를 씁니다\)`, `Rate limit: you can search again in $1 min $2 s. (Trade site searches in your browser share this limit)`),
	rule(`요청 제한: (\d+)초 뒤에 다시 눌러 주세요\.`, `Rate limit: try again in $1 s.`),
	rule(`거래소 오류 \((\d+)\)`, `Trade site error ($1)`),
	rule(`※ (\d+)분 전에 검색한 결과 \(같은 아이템은 10분 동안 다시 검색하지 않음\)`, `※ Result from $1 min ago (the same item is not searched again for 10 min)`),
	rule(`· 아이템 레벨 (\d+)`, `· item level $1`),
	rule(`내 검색 옵션 (\d+)개 보기`, `Show my $1 search mods`),
	rule(`※ 디바인 환율을 못 받아 1 디바인 = ([\d.]+) 카오스로 계산`, `※ Divine rate unavailable; using 1 divine = $1 chaos`),
	rule(`검색 여유: 앞으로 5분 안에 (\d+)번`, `Searches left in the next 5 min: $1`),
	rule(`\(1 카오스로 ([\d.,]+)개\)`, `($1 per chaos)`),
	rule(`들고 있는 ([\d.,]+)개`, `Your stack of $1`),
	rule(`(\S+ (?:카오스|디바인)) → (\S+)개`, `$1 → $2`),
	rule(`키 (\d+)$`, `Key $1`),
	rule(`새 버전 (\S+)이 있습니다\. \(지금 버전 (\S+)\)\n지금 업데이트할까요\?`, "Version $1 is available. (current $2)\nUpdate now?"),
	rule(`버전 (\S+) ·`, `Version $1 ·`),
	rule(`버전 (\S+)$`, `Version $1`),
	rule(`^검 · `, `Sword · `),
	rule(`^활 · `, `Bow · `),
	rule(`(^| )약 `, `$1~`),
}

var trWords = map[string]string{
	// 패널 공통
	"Exile Appraiser 설정": "Exile Appraiser Settings", "Exile Appraiser": "Exile Appraiser",
	"내 아이템 예상 판매가": "Estimated price of my item", "내 시신 예상 판매가": "Estimated price of my corpse", "예상 판매가": "Estimated price",
	"등록가 기준 어림값": "rough, from asking prices", "어림하기 어려움": "hard to estimate",
	" 이하 · 팔기 어려움": " or less · hard to sell",
	"빨리 팔려면 (최저 등록가)": "Quick sale (lowest listing)", "빨리 팔려면 (최저가에서 20% 낮춤)": "Quick sale (20% under lowest)",
	"빨리 팔려면": "Quick sale", "느긋하게": "Patient",
	"적정가 (세 번째로 싼 매물)": "Fair price (third cheapest)",
	"※ 같은 가격 매물이 많아 20% 낮춤": "※ Many listings at the same price: lowered 20%",
	" · 내 것이 옵션이 더 맞아 더 받을 수 있음": " · mine matches more mods, may fetch more",
	"고유 아이템은 옵션 수치 차이를 아직 반영하지 않습니다.": "Roll differences on uniques are not taken into account yet.",
	"가격대": "Price tiers", "칸을 누르면 매물 보기": "click a cell to see listings", "줄을 누르면 매물 보기": "click a row to see listings",
	"맞는 옵션": "Mods matched", "매물 없음": "No listings", "매물": "Listings", "하가": "Low", "중가": "Mid", "고가": "High", "최고가": "Top",
	"검색 안 함": "not searched", "비슷한 매물이 없습니다.": "No similar listings.",
	"내 검색 옵션 보기": "Show my search mods", "내 검색 옵션": "My search mods", "× 검색에 못 넣은 줄: ": "× Could not search: ",
	"검색 범위: ": "Scope: ", "전체 (창고 등록·상점 등록 모두)": "All (stash and merchant listings)", "접속 중인 판매자만": "Online sellers only",
	"상점 등록 매물만 (바로 구입 가능, 창고 등록 제외)": "Merchant listings only (instant buyout, no stash listings)",
	" · 등록 1일 이내":                 " · listed within 1 day",
	"같은 고유 아이템": "Same unique", "같은 시신": "Same corpse", "같은 지도": "Same map", "같은 아이템": "Same item",
	"레벨 무관 매물 검색 중…": "Searching any level…", "레벨·퀄리티 무관": "Any level / quality", "레벨 무관": "Any level",
	"같은 레벨 매물이 없어 레벨 무관 등록가 기준": "No same-level listings; based on any level",
	" 매물의 등록가 기준": " listings' asking prices",
	"현재 시세": "Current price", "시세를 찾지 못했습니다.": "No price found.", " 1개": " Each",
	"poe.ninja 시세 (게임 내 화폐 거래소 기준)":                    "poe.ninja price (in-game currency exchange)",
	"거래소 대량 거래 최저 등록가 (창고 등록, 접속 중인 판매자)":          "Lowest bulk-exchange listing (stash, online sellers)",
	"거래소 대량 거래에서 세 번째로 싼 등록가 (창고 등록, 접속 중인 판매자)": "Third-cheapest bulk-exchange listing (stash, online sellers)",
	// 진행·오류
	"검색 중…": "Searching…", "비싼 쪽 검색 중…": "searching the expensive end…", "매물 가격 받는 중…": "Fetching listing prices…",
	"안 팔린 매물 확인 중…": "Checking unsold listings…", "시세 받는 중…": "Fetching price…", "대량 거래 검색 중…": "Searching bulk exchange…",
	"아이템 글자를 읽지 못했습니다.": "Could not read the item text.", "아이템 위에 마우스를 올리고 다시 눌러 주세요.": "Hover the item and press again.",
	"아이템 글자를 복사하지 못했습니다.": "Could not copy the item text.", "게임 창에서 아이템 위에 마우스를 올리고 눌러 주세요.": "Hover an item in the game window and press the key.",
	"거래소 기본 자료를 받지 못했습니다. 프로그램을 다시 켜 주세요.": "Could not load trade data. Please restart the program.",
	"미확인 아이템은 옵션을 알 수 없어 검색하지 않습니다.":       "Unidentified items cannot be searched.",
	"시신 이름을 읽지 못했습니다.": "Could not read the corpse name.",
	"이 버전은 희귀·마법·고유 장비만 검색합니다.": "This version only searches rare, magic and unique gear.",
	"검색할 옵션을 찾지 못했습니다.": "No searchable mods found.",
	"거래소가 이 아이템 이름을 알아보지 못했습니다: ": "The trade site did not recognise this item name: ",
	"overlay-log.txt를 보내 주시면 맞춰 넣겠습니다.": "Send overlay-log.txt so it can be added.",
	"거래소가 요청 제한으로 막았습니다. 화면 아래의 남은 시간을 확인해 주세요.": "Rate limited by the trade site. See the remaining time below.",
	"거래소가 접속을 막았습니다 (403). overlay-log.txt를 보내 주세요.":   "The trade site refused the connection (403). Please send overlay-log.txt.",
	"거래소가 검색 조건을 거부했습니다 (400). overlay-log.txt를 보내 주세요.": "The trade site rejected the query (400). Please send overlay-log.txt.",
	"통신 오류: ": "Network error: ", "프로그램 오류가 났습니다. overlay-log.txt를 보내 주세요.": "Program error. Please send overlay-log.txt.",
	"옵션 목록이 비어 있음": "mod list is empty", "리그 목록을 읽지 못함": "could not read the league list",
	"거래소 자료를 받는 중…": "Loading trade data…", "거래소 자료를 받지 못했습니다: ": "Could not load trade data: ",
	"게임을 찾는 중… 게임을 켜면 자동으로 붙습니다": "Looking for the game… it attaches automatically once the game runs",
	"준비됨 · 리그: ": "Ready · League: ", "게임 창에서 아이템 위에 ": "In game, hover an item and press ", " · 닫기: ": " · Close: ",
	"설정·끄기: 작업 표시줄 오른쪽 아이콘": "Settings / quit: tray icon", "게임에 붙었습니다: ": "Attached to the game: ",
	"조합키를 등록하지 못했습니다.": "could not be registered as a hotkey.", "트레이 아이콘 → 설정에서 다른 키로 바꿔 주세요.": "Tray icon → Settings to pick another key.",
	"게임을 찾지 못함": "game not found", "게임: ": "Game: ", "✔ 복사됨": "✔ Copied",
	"관리자 권한으로 실행하지 못했습니다.\n실행할 때 뜨는 허용 창에서 '예'를 눌러 주세요.": "Could not run as administrator.\nPlease click Yes on the permission prompt.",
	"창을 만들지 못했습니다.": "Could not create the window.",
	"Exile Appraiser — 왼쪽: 설정, 오른쪽: 메뉴": "Exile Appraiser — left: settings, right: menu",
	// 매물 비교표
	"내 아이템": "My item", "판매자 · 등록": "Seller · listed", "구매 방법": "How to buy", "등록 시각 모름": "listing time unknown",
	" · 가격 주의": " · price suspect", " (주의)": " (caution)",
	"즉시 구입 · 상점 등록": "Instant buyout · merchant", " 골드": " gold", "귓말 거래 · 창고 등록": "Whisper trade · stash", "접속 중": "online", "오프라인": "offline",
	"기본 수치": "Base stats", "베이스": "Base", "아이템 레벨": "Item level", "영향력": "Influence", "타락 아님": "Not corrupted", "타락": "Corrupted",
	"내 것과 다름": "differs from mine", "고유 옵션": "Unique mods", "기타": "Other", "없음": "None", "있음": "Yes",
	"전체 합계": "Totals", "생명력 합계": "Total Life", "원소 저항 합계 %": "Total Elemental Resistance %", "카오스 저항 합계 %": "Total Chaos Resistance %",
	"생명력": "Life", "원소 저항": "Elemental Res", "카오스 저항": "Chaos Res",
	"①② 내 검색 옵션": "①② my search mods", "흰색 = 내 것과 같음": "White = same as mine", "초록 = 더 좋음 ▲": "Green = better ▲",
	"빨강 = 낮거나 없음 ▼": "Red = lower or missing ▼", "갈색 = 다른 옵션": "Brown = other mod", "파랑 = 제작": "Blue = crafted",
	"거래소에서 이 검색 열기 (즉시 구입·은신처 이동은 거래소에서)": "Open this search on the trade site (buy out / travel to hideout there)",
	"처음 매물로": "Back to the first listings",
	"접두": "Prefix", "접미": "Suffix", "고정": "Implicit", "제작": "Crafted", "분열": "Fractured",
	"디바인": "divine", "카오스": "chaos",
	// 종류·희귀도·영향력
	"희귀": "Rare", "마법": "Magic", "고유": "Unique", "일반": "Normal", "화폐": "Currency", "점술 카드": "Divination Card",
	"장화": "Boots", "장갑": "Gloves", "투구": "Helmet", "갑옷": "Body Armour", "방패": "Shield", "화살통": "Quiver", "반지": "Ring", "목걸이": "Amulet",
	"허리띠": "Belt", "플라스크": "Flask", "심연 주얼": "Abyss Jewel", "주얼": "Jewel", "클로": "Claw", "룬 단검": "Rune Dagger", "단검": "Dagger",
	"셉터": "Sceptre", "전쟁지팡이": "Warstaff", "지팡이": "Staff", "마법봉": "Wand", "한손 도끼": "One Hand Axe", "양손 도끼": "Two Hand Axe",
	"한손 철퇴": "One Hand Mace", "양손 철퇴": "Two Hand Mace", "양손 검": "Two Hand Sword", "스킬 젬": "Skill Gem", "보조 젬": "Support Gem", "시신": "Corpse", "지도": "Map",
	"쉐이퍼": "Shaper", "엘더": "Elder", "십자군": "Crusader", "대속자": "Redeemer", "사냥꾼": "Hunter", "전쟁군주": "Warlord",
	// 설정 창·메뉴
	"테마": "Theme", "설정 창과 시세창 색이 함께 바뀝니다": "Recolours this window and the price panel",
	"서버": "Server", "카카오 (한글 클라이언트)": "Kakao (Korean client)", "글로벌 (영어 클라이언트)": "Global (English client)",
	"검색 단축키": "Search hotkey", "칸을 누른 뒤 원하는 키 조합을 누르세요": "Click the box, then press the key combination",
	"패널 닫기 키": "Close-panel key", "수치 여유": "Value tolerance", "패널이 뜨는 자리": "Panel position",
	"끌어 둔 자리 기억 (끌기 전에는 마우스 옆)": "Remember where I dragged it", "항상 마우스 옆": "Always next to the mouse",
	"판매자 범위": "Seller scope", "즉시 구입 가능한 매물만 (상점 등록)": "Instant-buyout listings only (merchant)", "전체 (창고 등록·오프라인 포함)": "All (stash listings and offline included)",
	"검색 깊이": "Search depth", "절약 (비슷한 매물 5건이면 멈춤)": "Light (stop at 5 similar listings)", "깊게 (세 단계 모두, 요청 많음)": "Deep (all three stages, more requests)",
	"내 계정 이름": "My account name", "적어 두면 내가 올린 매물은 시세에서 뺍니다": "My own listings are left out of the prices",
	"프로그램 끄기": "Quit", "닫기": "Close", "저장": "Save", "설정": "Settings",
	"연결됨": "connected", "자료를 받는 중…": "loading data…", "자료를 받지 못함 (프로그램을 다시 켜 주세요)": "data not loaded (please restart)", " (받지 못해 임시값)": " (fallback value)",
	"거래소 상태: ": "Trade site: ", "리그: ": "League: ", "환율: ": "Rate: ",
	"글로벌 영어판 거래소 (pathofexile.com)": "Global trade site (pathofexile.com)", "카카오 한글판 거래소 (poe.kakaogames.com)": "Kakao trade site (poe.kakaogames.com)",
	"검색 단축키가 비어 있습니다. 칸을 누르고 키 조합을 눌러 주세요.": "The search hotkey is empty. Click the box and press a key combination.",
	"시세 오버레이를 끌까요?": "Quit the price overlay?",
	"스타트 런처": "Start Launcher", "실행할 게임을 고르세요": "Choose a game", "시세 오버레이 시작": "Start the price overlay",
	"준비 중 · 아직 사용할 수 없습니다": "Coming soon · not available yet",
	"내 옵션 기준 매물": "Listings matching my mods", "줄을 누르면 검색하고 최저가를 받음": "click a row to search and fetch the lowest prices",
	"내 옵션 기준 최저가": "Lowest price for my mods", "세 번째로 싼 매물": "Third cheapest",
	"눌러서 검색 ▶": "click to search ▶", "요청 중…": "requesting…", "이름만으로 다시 검색 ▶": "search by name only ▶",
	"오래 안 팔린 매물 없음 ▶": "no long-unsold listings ▶", "하루 넘게 안 팔린 매물 확인": "Check listings unsold for over a day",
	" · 싼 매물": " · cheapest",
	"검색 옵션": "Search mods", "옵션을 하나 이상 체크하면 검색할 수 있습니다": "Tick at least one mod to search",
	"체크한 옵션으로 검색": "Search with the ticked mods", "자동 검색 티어": "Auto-search tier",
	"T1만 자동 체크": "Auto-tick T1 only", "전부 자동 체크 (티어 무관)": "Auto-tick all (any tier)",
	"이 창을 닫아도 프로그램은 꺼지지 않고 트레이(시계 옆 아이콘)에서 계속 실행됩니다": "Closing this window keeps the program running in the tray (icon next to the clock)",
	"Exile Appraiser가 계속 실행 중입니다": "Exile Appraiser is still running",
	"창을 닫아도 꺼지지 않습니다. 작업 표시줄 오른쪽(시계 옆) 아이콘에서 설정을 다시 열거나 프로그램을 끌 수 있습니다.": "Closing the window does not quit. Use the tray icon next to the clock to reopen settings or quit.",
	"어두운": "Dark", "밝은": "Light", "화사한": "Vivid", "게임 UI 풍": "Game UI", "시원한": "Cool", "스페이스": "Space",
}

var (
	trOnce  sync.Once
	trRepl  *strings.Replacer
	trCache sync.Map
	hangul  = regexp.MustCompile(`[가-힣]`)
)

func english() bool { return cfg.Server == 1 }

// 화면에 내보낼 글자를 지금 언어로 옮김
func tr(s string) string {
	if !english() || s == "" || !hangul.MatchString(s) {
		return s
	}
	if v, ok := trCache.Load(s); ok {
		return v.(string)
	}
	if v, ok := trWords[strings.TrimSpace(s)]; ok { // 통째로 아는 글자는 그대로 옮김
		v = strings.Replace(s, strings.TrimSpace(s), v, 1)
		trCache.Store(s, v)
		return v
	}
	trOnce.Do(func() {
		keys := make([]string, 0, len(trWords))
		for k := range trWords {
			keys = append(keys, k)
		}
		// 긴 낱말부터 맞춰야 "매물 없음"이 "매물"보다 먼저 걸림
		sort.Slice(keys, func(a, b int) bool {
			if len(keys[a]) != len(keys[b]) {
				return len(keys[a]) > len(keys[b])
			}
			return keys[a] < keys[b]
		})
		var pairs []string
		for _, k := range keys {
			pairs = append(pairs, k, trWords[k])
		}
		trRepl = strings.NewReplacer(pairs...)
	})
	out := s
	for _, r := range trRules {
		out = r.re.ReplaceAllString(out, r.to)
	}
	out = trRepl.Replace(out)
	trCache.Store(s, out)
	return out
}

func trLines(in []Line) []Line {
	if !english() {
		return in
	}
	out := make([]Line, len(in))
	for i, l := range in {
		l.Text, l.Right = tr(l.Text), tr(l.Right)
		if len(l.Cells) > 0 {
			cs := make([]Cell, len(l.Cells))
			for k, c := range l.Cells {
				c.Text, c.Tag = tr(c.Text), tr(c.Tag)
				cs[k] = c
			}
			l.Cells = cs
		}
		if len(l.Segs) > 0 {
			sg := make([]Cell, len(l.Segs))
			for k, c := range l.Segs {
				c.Text, c.Tag = tr(c.Text), tr(c.Tag)
				sg[k] = c
			}
			l.Segs = sg
		}
		out[i] = l
	}
	return out
}
