package main

import (
	"regexp"
	"strings"
)

// 글로벌(영어) 클라이언트에서 복사한 글자를 한글판과 같은 뼈대로 바꿈.
// 바꾸는 것은 "아이템 종류:" 같은 틀과 머리줄뿐이고, 아이템 이름과 옵션 줄은 영어 그대로 둠
// (옵션은 pathofexile.com 거래소의 영어 옵션 목록과 맞춰 찾음).

var enClass = map[string]string{
	"Boots": "장화", "Gloves": "장갑", "Helmets": "투구", "Body Armours": "갑옷", "Shields": "방패", "Quivers": "화살통",
	"Rings": "반지", "Amulets": "목걸이", "Belts": "허리띠",
	"Life Flasks": "플라스크", "Mana Flasks": "플라스크", "Hybrid Flasks": "플라스크", "Utility Flasks": "플라스크",
	"Abyss Jewels": "심연 주얼", "Jewels": "주얼",
	"Bows": "활", "Claws": "클로", "Rune Daggers": "룬 단검", "Daggers": "단검", "Sceptres": "셉터",
	"Warstaves": "전쟁지팡이", "Staves": "지팡이", "Wands": "마법봉",
	"One Hand Axes": "한손 도끼", "Two Hand Axes": "양손 도끼", "One Hand Maces": "한손 철퇴", "Two Hand Maces": "양손 철퇴",
	"Two Hand Swords": "양손 검", "One Hand Swords": "검", "Thrusting One Hand Swords": "검",
	"Maps": "지도", "Corpses": "시신", "Skill Gems": "스킬 젬", "Support Gems": "보조 젬",
}

var enRarity = map[string]string{"Normal": "일반", "Magic": "마법", "Rare": "희귀", "Unique": "고유", "Currency": "화폐", "Gem": "젬", "Divination Card": "점술 카드"}

var enInfluence = map[string]string{
	"Shaper": "쉐이퍼", "Elder": "엘더", "Crusader": "십자군", "Redeemer": "대속자", "Hunter": "사냥꾼", "Warlord": "전쟁군주",
	"Fractured": "분열된", "Synthesised": "결합된",
}

var enHead = strings.NewReplacer(
	"Implicit Modifier", "고정 속성 부여", "Master Crafted", "제작", "Fractured", "분열된",
	"Prefix Modifier", "접두어 속성 부여", "Suffix Modifier", "접미어 속성 부여", "Enchant", "인챈트",
)

var enTier = strings.NewReplacer("(Tier: ", "(등급: ", "(Rank: ", "(단계: ")

var enItemLine = regexp.MustCompile(`^(.+) Item$`)

func isEnglish(text string) bool {
	return strings.Contains(text, "Item Class:") || (strings.Contains(text, "Rarity:") && !strings.Contains(text, "아이템 희귀도:"))
}

func enToKo(text string) string {
	lines := strings.Split(text, "\n")
	for i, raw := range lines {
		ln := strings.TrimSpace(raw)
		switch {
		case strings.HasPrefix(ln, "Item Class:"):
			c := strings.TrimSpace(strings.TrimPrefix(ln, "Item Class:"))
			if k, ok := enClass[c]; ok {
				c = k
			}
			ln = "아이템 종류: " + c
		case strings.HasPrefix(ln, "Rarity:"):
			r := strings.TrimSpace(strings.TrimPrefix(ln, "Rarity:"))
			if k, ok := enRarity[r]; ok {
				r = k
			}
			ln = "아이템 희귀도: " + r
		case strings.HasPrefix(ln, "Item Level:"):
			ln = "아이템 레벨:" + strings.TrimPrefix(ln, "Item Level:")
		case strings.HasPrefix(ln, "Requirements:"):
			ln = "요구사항:"
		case strings.HasPrefix(ln, "Sockets:"):
			ln = "홈:" + strings.TrimPrefix(ln, "Sockets:")
		case strings.HasPrefix(ln, "Note:"):
			ln = "메모:" + strings.TrimPrefix(ln, "Note:")
		case ln == "Unidentified":
			ln = "미확인"
		case ln == "Corrupted":
			ln = "타락"
		case strings.HasPrefix(ln, "{"):
			// 머리줄: 따옴표 앞부분(종류)과 등급 표시만 바꾸고, 옵션 이름과 꼬리표는 그대로
			head, rest := ln, ""
			if q := strings.Index(ln, "\""); q >= 0 {
				head, rest = ln[:q], ln[q:]
			} else if d := strings.Index(ln, "—"); d >= 0 {
				head, rest = ln[:d], ln[d:]
			}
			ln = enHead.Replace(head) + enTier.Replace(rest)
			ln = enTier.Replace(ln)
		default:
			if m := enItemLine.FindStringSubmatch(ln); m != nil && !strings.Contains(ln, ":") {
				if k, ok := enInfluence[m[1]]; ok {
					ln = k + " 아이템"
				} else if len(strings.Fields(m[1])) <= 3 {
					ln = m[1] + " 아이템" // Searing Exarch Item 같은 그 밖의 표시 줄
				}
			}
		}
		lines[i] = ln
	}
	return strings.Join(lines, "\n")
}
