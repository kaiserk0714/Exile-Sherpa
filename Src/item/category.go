package main

import (
	"strings"
)

var influenceKo = map[string]string{"shaper": "쉐이퍼", "elder": "엘더", "crusader": "십자군", "redeemer": "대속자", "hunter": "사냥꾼", "warlord": "전쟁군주"}

var catTable = [][2]string{
	{"장화", "armour.boots"}, {"장갑", "armour.gloves"}, {"투구", "armour.helmet"}, {"갑옷", "armour.chest"},
	{"방패", "armour.shield"}, {"화살통", "armour.quiver"}, {"반지", "accessory.ring"}, {"목걸이", "accessory.amulet"},
	{"허리띠", "accessory.belt"}, {"플라스크", "flask"}, {"심연 주얼", "jewel.abyss"}, {"스킬 군 주얼", "jewel.cluster"}, {"주얼", "jewel"},
	{"활", "weapon.bow"}, {"클로", "weapon.claw"}, {"룬 단검", "weapon.runedagger"}, {"단검", "weapon.dagger"},
	{"셉터", "weapon.sceptre"}, {"전쟁지팡이", "weapon.warstaff"}, {"지팡이", "weapon.staff"}, {"마법봉", "weapon.wand"},
	{"한손 도끼", "weapon.oneaxe"}, {"양손 도끼", "weapon.twoaxe"}, {"한손 철퇴", "weapon.onemace"}, {"양손 철퇴", "weapon.twomace"},
	{"양손 검", "weapon.twosword"}, {"양손검", "weapon.twosword"}, {"검", "weapon.onesword"},
}

func category(class string) string {
	for _, c := range catTable {
		if strings.Contains(class, c[0]) {
			return c[1]
		}
	}
	return ""
}
