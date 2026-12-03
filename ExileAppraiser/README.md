# Exile Appraiser

**한국어** | [English](README.en.md) · [Exile Sherpa](../README.md)의 도구

[내려받기](#내려받기) · [동작 방식](#이-프로그램이-하는-일-정확한-동작) · [하지 않는 일](#이-프로그램이-하지-않는-일) · [감사한 분들](#감사한-분들) · [라이선스](#라이선스)

Path of Exile 1에서 아이템 위에 마우스를 올리고 단축키를 누르면, 거래소의 비슷한 매물 가격을 게임 화면 옆에 보여 주는 시세 확인 프로그램입니다. 내 아이템을 얼마에 팔지 정하는 용도로 만들었습니다.

**This product isn't affiliated with or endorsed by Grinding Gear Games in any way.**

**이 제품은 어떤 식으로도 Grinding Gear Games와 제휴하지 않았으며 Grinding Gear Games의 보증을 받지 않았습니다.**

카카오게임즈와도 제휴하거나 보증받지 않았습니다. 사용에 따른 책임은 사용자에게 있습니다.

## 내려받기
- **[Exile Appraiser.exe 내려받기](https://github.com/kaiserk0714/Exile-Sherpa/raw/main/ExileAppraiser/Download/Exile%20Appraiser.exe)** (최신 버전, 설치 없이 실행)
- 이 폴더의 [Download](Download) 폴더에 같은 파일이 있습니다. 지난 버전은 [Releases](https://github.com/kaiserk0714/Exile-Sherpa/releases)에서 받을 수 있습니다.
- 서명이 없는 프로그램이라 처음 실행할 때 윈도우가 경고를 띄울 수 있습니다.

## 이 프로그램이 하는 일 (정확한 동작)

### 단축키를 눌렀을 때 (기본 Ctrl+D)
1. 게임 창에 아이템 복사 키(Ctrl+C)를 **한 번** 보냅니다. 게임이 원래 제공하는 "아이템 글자 복사" 기능입니다.
2. 클립보드에 복사된 아이템 글자를 **한 번** 읽습니다.
3. 거래소에 **검색 한 번**을 보내고, 매물이 있으면 가장 싼 10건의 **가격 받기 한 번**을 이어서 보냅니다. 공식 거래소 사이트에서 검색 버튼을 한 번 누른 것과 같은 단위입니다.
4. 결과(내 옵션 기준 최저가, 예상 판매가)를 화면에 보여 줍니다.

### 그 밖의 요청은 사용자가 누를 때만
- 옵션 체크를 바꾸거나 최소~최대 수치를 고친 뒤 **"체크한 옵션으로 검색" 줄을 눌렀을 때** 검색 한 번 + 가격 받기 한 번
- **"하루 넘게 안 팔린 매물 확인" 줄을 눌렀을 때** 검색 한 번 + 가격 받기 한 번
- 옵션 체크, 숫자 입력, 매물 비교표 열기, 다음 매물 보기는 거래소에 아무것도 보내지 않습니다.
- 같은 아이템은 10분 동안 다시 검색하지 않고 받아 둔 결과를 보여 줍니다.

### 프로그램을 켤 때
- 거래소의 옵션 목록, 아이템 목록, 리그 이름을 받습니다(하루에 한 번, 이후에는 저장해 둔 파일 사용).
- poe.ninja에서 화폐 시세를 받습니다.
- 이 저장소의 최신 릴리스 버전을 확인하고, 새 버전이 있으면 업데이트할지 묻습니다.

## 이 프로그램이 하지 않는 일
- **자동 반복 없음**: 타이머나 화면 인식으로 스스로 검색하지 않습니다. 모든 거래소 요청은 사용자의 키 입력이나 클릭 한 번에서 시작합니다.
- **거래 자동화 없음**: 귓말 보내기, 파티 초대, 거래 요청, 구매, 은신처 이동을 하지 않습니다. 구매가 필요하면 "거래소에서 이 검색 열기"로 공식 거래소 페이지를 브라우저에 열 뿐입니다.
- **게임 메모리·게임 파일 접근 없음**: 게임 프로세스의 메모리나 게임 파일을 읽거나 고치지 않습니다. 게임 창의 위치와 프로세스 이름만 확인합니다.
- **로그인 정보 사용 없음**: 계정 로그인, 쿠키(POESESSID), 비밀번호를 쓰지 않습니다.
- **마우스 조작 없음**: 마우스 위치를 옮기거나 대신 클릭하지 않습니다.

## 알아 둘 점
- **거래소 조회 방식**: 공식 거래소 웹사이트가 쓰는 검색 주소(`/api/trade/search`, `/api/trade/fetch`, `/api/trade/exchange`, `/api/trade/data/*`)를 사용합니다. 이 주소들은 Grinding Gear Games의 공식 개발자 문서에 실린 API가 아닙니다. 다른 시세 확인 도구들과 같은 방식이지만, GGG가 허용을 보장한 것은 아닙니다.
- **요청 제한 준수**: 거래소가 응답에 알려 주는 요청 한도를 읽고 그 안에서만 보냅니다. 한도에 가까우면 기다리거나 보내지 않습니다. 이 한도는 같은 인터넷 주소의 브라우저 거래소 검색과 함께 셉니다.
- **키 가로채기**: 시세 창이 떠 있는 동안 닫기 키(기본 스페이스)는 게임으로 넘어가지 않습니다. 숫자 칸에 입력하는 동안에는 숫자·소수점·백스페이스·Enter·Esc도 게임으로 넘어가지 않습니다. 입력을 끝내거나 창을 닫으면 원래대로 돌아갑니다.
- **관리자 권한**: 게임이 관리자 권한으로 실행되는 경우에도 단축키와 복사 키가 동작하도록 관리자 권한으로 실행합니다.
- **지원 범위**: Path of Exile 1의 카카오 한글판(poe.kakaogames.com)과 글로벌 영어판(pathofexile.com). Path of Exile 2는 아직 지원하지 않습니다.
- **지원 운영체제**: 윈도우만 지원합니다. 리눅스와 macOS는 지원하지 않습니다. 다른 운영체제용으로 만들고 싶다면 이 저장소의 소스를 자유롭게 가져다 쓰면 됩니다([MIT License](../LICENSE)). 아이템 해석·거래소 통신·시세 계산(`ExileAppraiser/Src`의 `item`, `trade`, `price`)은 운영체제와 무관한 코드이고, 화면과 입력(`ui`, `platform`)만 새로 만들면 됩니다.

## 프로그램이 만드는 파일 (exe와 같은 폴더)
| 파일 | 내용 |
|---|---|
| `overlay-settings.json` | 설정 (단축키, 테마, 서버, 계정 이름 등) |
| `overlay-log.txt` | 동작 기록. **복사한 아이템 글자가 그대로 적힙니다** (메모에 적은 가격 포함) |
| `stats-cache.json`, `items-cache.json`, `static-cache.json` | 거래소에서 받은 옵션·아이템 목록 |
| `overlay-limits.json` | 요청 한도 기록 |

이 파일들은 내 컴퓨터에만 저장되고 어디에도 보내지 않습니다.

## 외부 접속 대상
- `poe.kakaogames.com` 또는 `www.pathofexile.com` — 거래소 조회
- `poe.ninja` — 화폐·아이템 시세
- `api.github.com`, `github.com` — 새 버전 확인과 받기

## 소스 폴더 구조
```
ExileAppraiser/Src/
  main.go      프로그램 시작점
  app/         설정, 버전, 로그
  item/        아이템 글자 해석
  trade/       거래소 통신 (요청, 요청 제한, 검색, 시세)
  price/       시세 계산 (검색 진행, 예상 판매가, 매물 비교)
  ui/          화면 (panel 시세창, settings 설정 창, launcher 런처, theme 테마, tray 트레이)
  platform/    윈도우 기능 (게임 창, 단축키, 클립보드)
  lang/        한글 → 영어 번역
  update/      자동 업데이트
  tests/       테스트 코드 (프로그램 동작에는 필요 없음)
  build/       빌드 도구와 아이콘
```
폴더는 보기 좋게 나눈 것이고, 모든 파일은 하나의 Go 패키지(`package main`)입니다. 그래서 `go build`를 폴더에서 바로 실행하지 않고, 빌드 도구가 파일을 한곳에 모은 뒤 빌드합니다.

## 직접 빌드하기
Go 1.21 이상과 Python 3(Pillow 포함)이 필요합니다.

```
python ExileAppraiser/Src/build/build.py
```

`ExileAppraiser` 폴더에 `Exile Appraiser.exe`가 만들어집니다. 윈도우에서는 `ExileAppraiser/Src/build/build.bat`을 더블클릭해도 됩니다.

버전별 바뀐 내용은 [CHANGELOG.md](CHANGELOG.md)에 있습니다.

## 감사한 분들

이 프로그램은 아래 분들이 만들고 공개해 주신 것 덕분에 존재합니다. 진심으로 감사드립니다.

### 커뮤니티
- **[Path of Exile 거래소](https://www.pathofexile.com/trade)** (Grinding Gear Games), **[카카오게임즈 거래소](https://poe.kakaogames.com/trade)**: 멋진 게임과 누구나 쓸 수 있는 거래소를 만들고 운영해 주셔서 감사합니다.
- **[poe.ninja](https://poe.ninja)**: 화폐와 아이템 시세 자료를 무료로 공개해 주셔서 감사합니다. 이 자료가 없었다면 시세 환산을 할 수 없었습니다.
- **[Awakened PoE Trade](https://github.com/SnosMe/awakened-poe-trade)**, **[Sidekick](https://github.com/Sidekick-Poe/Sidekick)**: 시세 확인 도구의 길을 먼저 내고 소스를 공개해 주셔서 감사합니다. 거래소에 요청을 얼마나, 어떻게 보내야 하는지 많이 배웠습니다. 코드를 가져다 쓰지는 않았습니다.

### 기술
- **[Go](https://go.dev)**: 훌륭한 언어와 도구를 무료로 공개해 주신 Go 팀과 기여자분들께 감사드립니다. 이 프로그램을 이 언어로 만들었습니다.

위 회사와 프로젝트는 이 프로그램과 관계가 없으며, 이 프로그램을 승인하거나 보증하지 않습니다.

## 자료 출처와 권리

- 이 프로그램이 보여 주는 거래소 매물과 시세 자료는 **Grinding Gear Games, 카카오게임즈, poe.ninja**의 것입니다. 그 자료에 대한 저작권과 그 밖의 모든 권리는 각 제공자에게 있으며, **우리에게는 아무 권리가 없습니다.**
- 이 프로그램은 자료를 다시 배포하지 않습니다. 사용자의 PC가 제공자의 서버에서 직접 받아 화면에 보여 주며, 속도를 위해 옵션·아이템 이름 목록 같은 기본 자료만 사용자의 PC에 잠시 보관합니다.
- **자료 제공자가 요청하면 해당 자료의 사용을 언제든지 즉시 중단합니다.** 이 경우 관련 기능은 예고 없이 동작하지 않게 되거나 삭제될 수 있습니다.
- 제공자가 주소나 정책을 바꾸거나 접근을 막는 경우에도 같은 일이 생길 수 있습니다. 이 프로그램은 그 자료가 계속 제공된다고 보장하지 않습니다.
- 자료 제공자께서 사용 중단을 원하시면 이 저장소의 [Issues](https://github.com/kaiserk0714/Exile-Sherpa/issues)로 알려 주세요.

## 라이선스
[MIT License](../LICENSE). 저작권 표시와 라이선스 문구를 남기면 누구나 자유롭게 쓰고 고치고 배포할 수 있습니다. 어떤 보증도 하지 않습니다.

실행 파일에 포함된 다른 소프트웨어의 라이선스는 [THIRD_PARTY_LICENSES.md](../THIRD_PARTY_LICENSES.md)에 있습니다.

## 제작
Jimmy's art space

---
**This product isn't affiliated with or endorsed by Grinding Gear Games in any way.**

**이 제품은 어떤 식으로도 Grinding Gear Games와 제휴하지 않았으며 Grinding Gear Games의 보증을 받지 않았습니다.**
