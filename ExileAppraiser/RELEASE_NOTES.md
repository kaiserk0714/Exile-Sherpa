업데이트 반영: 2026/12/03 07:58 GMT

## 한국어

**[업데이트 - 추가]**
- 매물 값이 크게 흩어져 있을 때(가운데 값이 최저가의 5배 초과) "예상가는 참고만" 경고 줄 표시

**[업데이트 - 변경]**
- 옵션 수치 읽기 수정: "1초마다 생명력 N 재생"처럼 글자에 숫자가 섞인 옵션의 수치가 절반으로 읽혀, 훨씬 낮은 수치의 매물까지 검색되던 문제 해결
- 무기: 무기 자체의 피해·공격 속도 옵션이 있으면 등급과 무관하게 DPS로 검색 (전에는 좋은 등급일 때만)
- "장착된 젬에 N레벨 보조 효과" 옵션은 여유 없이 그 레벨 그대로 검색
- 낚시성 최저가 판정 변경: 가장 싼 값이 그다음 값의 절반 미만이고 그 위 매물들의 값이 서로 비슷할 때만 그 위 값을 기준으로 함. 값이 흩어져 있을 때 싼 매물을 빼 버려 예상가가 높게 나오던 문제 해결

**[업데이트 - 삭제]**
- none

---

## English

**[Update - Add]**
- Warning line when listing prices are widely spread (median more than 5× the lowest): treat the estimate as a rough guide

**[Update - Change]**
- Fixed mod value parsing: mods whose text contains a literal number (e.g. "Regenerate N Life per second" in the Korean client) were read at about half their value, so much weaker listings were included
- Weapons: searched by DPS whenever the weapon has its own damage or attack speed mods, regardless of tier (previously only for good tiers)
- "Socketed Gems are Supported by Level N" mods are searched at exactly that level, with no margin
- Bait-price detection changed: the lowest price is skipped only when it is under half of the next one and the listings above it are close to each other. Fixes estimates that came out too high when prices were scattered

**[Update - Delete]**
- none
