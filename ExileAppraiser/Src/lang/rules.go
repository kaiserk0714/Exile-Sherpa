package main

import (
	"regexp"
)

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
	rule(`※ 아래 가격은 조건을 바꾸기 전 결과입니다 · 다시 검색해야 바뀝니다`, `※ Prices below are from before your changes · search again to update`),
	rule(`검색 여유: 0번 · 지금 누르면 약 (\d+)초 기다린 뒤 검색합니다`, `Searches left: 0 · a search now waits about $1 s first`),
	rule(`검색 여유: 0번 · 한도를 다 써서 잠시 뒤에 검색됩니다`, `Searches left: 0 · limit used up, the next search will wait`),
	rule(`※ 최저가 (.+?)는 다른 매물보다 훨씬 싸서 두 번째 값을 기준으로 함`, `※ The lowest ($1) is far below the rest, so the second lowest is used`),
	rule(`\[무기\] `, `[Weapon] `),
	rule(`물리 DPS`, `Physical DPS`),
	rule(`원소 DPS`, `Elemental DPS`),
	rule(`전체 DPS`, `Total DPS`),
	rule(`※ 매물이 (\d+)건뿐이라 예상가는 참고만 하세요`, `※ Only $1 listing(s) · treat the estimate as a rough guide`),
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
