<p align="center"><a href="https://connect-orrery.github.io/orrery/ko/"><img src="../../docs/images/hero.svg" alt="Orrery"></a></p>
<h1 align="center">Orrery</h1>
<p align="center"><b>PC는 집에, 모든 것은 내 곁에. 닿는 화면마다, 새것처럼.</b><br>내가 있는 곳이 곧 Studio. 모든 화면 뒤에, 나의 가장 좋은 PC와 AI.</p>
<h3 align="center"><a href="https://connect-orrery.github.io/orrery/ko/">공식 웹사이트 둘러보기 →</a></h3>
<p align="center">
  <a href="../../README.md">English</a> ·
  <a href="README.zh.md">简体中文</a> ·
  <a href="README.zh-tw.md">繁體中文</a> ·
  <a href="README.ja.md">日本語</a> ·
  <b>한국어</b> ·
  <a href="README.de.md">Deutsch</a> ·
  <a href="README.es.md">Español</a> ·
  <a href="README.fr.md">Français</a> ·
  <a href="README.pt.md">Português</a>
</p>
<p align="center">
  <a href="https://github.com/connect-orrery/orrery/releases/latest"><img src="https://img.shields.io/github/v/release/connect-orrery/orrery?color=d4a54a" alt="Release"></a>
  <a href="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml"><img src="https://github.com/connect-orrery/orrery/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <img src="https://img.shields.io/badge/Windows-10%20%7C%2011-5fb3d9" alt="Windows 10 and 11">
  <a href="../../LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-66717f" alt="License"></a>
</p>

Orrery는 PC 화면을 TV, 태블릿, 노트북, 휴대폰으로 실시간 전송합니다. 게임도, 파일도, AI와 나누던 이야기도, 지금 눈앞에 있는 화면에서 여세요.

Studio PC는 집에서 가장 좋은 Windows 컴퓨터를 말합니다. 화면은 이미 가진 것이면 거의 무엇이든 좋습니다.

<p align="center"><img src="../../docs/images/screens.ko.svg" alt="Studio PC와 그 화면을 보여 주는 집 안의 기기, 원격 근무지, 다른 집, 휴대폰"></p>

## 할 수 있는 일

| 예 | 결과 |
| --- | --- |
| **거실이 오락실로** | TV에서 Steam을 열면 라이브러리가 통째로 눈앞에. 게임패드를 들고 소파에 앉기만 하면 됩니다. |
| **선 없는 두 번째 모니터** | 모니터 옆에 태블릿을 세워 두면 바탕 화면이 넓어집니다. 오래된 노트북도 좋습니다. |
| **나갈 때는 가벼운 노트북만** | 그래픽 카드, 프로그램, 파일은 집에서 기다립니다. 노트북은 가벼울수록 좋습니다. |
| **친구와 나누기** | 친구는 자기 집 TV로 플레이합니다. 게임패드 권한만 주면 되고, 일요일이 되면 접속은 저절로 끝납니다. |
| **TV가 왜 느린지 AI에게 물어보기** | 메모리, 저장 공간, 앱을 하나하나 살펴보고 무엇이 문제인지 알려 줍니다. |
| **[Google TV를 가볍게](#ai로-google-tv-대청소)** | 한 번도 열지 않은 기본 설치 앱을 AI가 찾아냅니다. 동의하면 앱을 끄고, 그만큼 메모리를 비웁니다. |

<img src="../../docs/images/home-light.ko.webp" alt="Orrery의 기기 목록">

## 집에서도 밖에서도, 같은 PC

최대 4K, 초당 120프레임, HDR 지원.

- **집에서는 로컬 네트워크(LAN)로.** Wi-Fi든 유선이든, 화면은 집 밖으로 나가지 않습니다.
- **밖에서는 인터넷으로.** Tailscale이 암호화하며, 공유기의 포트를 열 필요가 없습니다. 중국 본토의 App Store에는 Tailscale이 없어서, 그곳의 iPhone은 AmneziaWG를 씁니다.
- **원하는 화면 방식.** PC 화면은 켜진 채로 화면이 하나 더 생깁니다. 이 화면만 쓰거나 PC와 똑같이 볼 수도 있습니다. 연결을 끊으면 PC의 바탕 화면은 원래대로입니다.
- **권한은 화면마다.** 보기만, 게임패드, 터치, 전체 제어. 끝나는 날도 정할 수 있습니다.
- **휴대폰이 리모컨입니다.** 모든 기기를 보고, PC를 잠그고, 터치패드와 키보드로도 씁니다.
- **가진 기기에서 작동합니다.** Android TV, Google TV, Apple TV, iOS, Android, Windows, macOS, Linux.

<p align="center">
  <img src="../../docs/images/device-light.ko.webp" width="560" alt="기기 페이지: 권한과 표시 방식">
  <img src="../../docs/images/touchpad-light.ko.webp" width="213" alt="터치패드와 키보드로 쓰는 휴대폰">
</p>

<details>
<summary>권한 자세히 보기</summary>

| 권한 | 보기와 앱 실행 | 게임패드 | 터치와 마우스 | 키보드 |
| --- | :-: | :-: | :-: | :-: |
| 화면만 | ✓ | – | – | – |
| 화면과 게임패드 | ✓ | ✓ | – | – |
| 화면과 터치 | ✓ | – | ✓ | – |
| 전체 제어 | ✓ | ✓ | ✓ | ✓ |

어떤 권한으로도 클립보드, 파일 전송, 서버 명령은 사용할 수 없습니다.

</details>

### 얼마나 빠른가요?

화면은 그래픽 카드가 하드웨어로 인코딩해 보냅니다. 초당 120프레임을 내려면 한 프레임을 8.3ms 안에 끝내야 합니다. 4K 한 프레임을 인코딩하는 데 실제로 걸리는 시간은 대략:

| 그래픽 카드 | 4K 한 프레임 | 알맞은 화질 |
| --- | --- | --- |
| RTX 40 시리즈 | 3.4 ms | 4K 120프레임 |
| RTX 3060 | 4–5 ms | 4K 120프레임 |
| GTX 1060 | 7–8 ms | 4K 60프레임 또는 1440p 120프레임 |

같은 세대라면 저렴한 카드도 인코딩만큼은 최상위 카드와 속도가 비슷합니다. 네트워크와 화면도 저마다 조금씩 지연을 더합니다. 화면이 끊기면 PC, 네트워크, 기기 중 어디가 문제인지 Orrery가 알려 줍니다. 중간에 화면을 저장하거나 변환하는 서버는 없습니다.

## AI의 손길은 PC 밖까지

내 AI는 Studio PC에 있고, 어느 화면에서든 말을 걸 수 있습니다. 애드온을 더하면 다른 기기를 들여다보고 손볼 수도 있습니다. Android 루팅은 필요 없고, 무엇이든 바꾸기 전에 먼저 묻습니다.

Claude Code, Codex, Cursor는 물론, MCP(Model Context Protocol)를 지원하는 다른 AI도 쓸 수 있습니다.

### 애드온

TV, 태블릿, 노트북은 하드웨어도 시스템도 다릅니다. 애드온은 그중 하나에 맞춰 만들어져 그 속을 속속들이 압니다.

첫 세 개는 Android TV와 Google TV용입니다. 하나는 하드웨어와 시스템을 읽고, 하나는 쓰지 않는 앱을 정리하고, 하나는 홈 화면을 광고 없는 것으로 바꿉니다. 다른 화면용도 차례로 나올 예정입니다.

| 애드온 | 플랫폼 | 용도 |
| --- | --- | --- |
| [TV 보고서](../../addons/android-tv/device-insight) | Android TV, Google TV | 하드웨어, 소프트웨어, 영상 성능, 설정 읽기 |
| [TV 정리](../../addons/android-tv/system-debloat) | Android TV, Google TV | 필요 없는 앱을 끄고 다시 켜기 |
| [깔끔한 홈 화면](../../addons/android-tv/home-screen) | Android TV, Google TV | 홈 화면을 광고 없는 것으로 바꾸고, 원래대로 되돌리기 |

애드온은 누구나, 어떤 플랫폼용으로든 만들 수 있습니다. [직접 만들어 보거나](../../sdk/PROTOCOL.md), [내 화면에 필요한 것을 알려 주세요](https://github.com/connect-orrery/orrery/issues).

### AI로 Google TV 대청소

많은 TV가 상자에서 꺼낼 때부터 설치한 적 없는 앱으로 가득합니다. 스토어, 데모, 체험판. 저절로 실행되어 얼마 안 되는 메모리를 채웁니다. TV를 연결하고 PC의 AI 에이전트에게 한마디만 하세요:

> Orrery로 내 TV 정리 좀 도와줘.

Orrery에서 ‘AI에게 맡기기’를 골라도 됩니다.

1. **먼저 살펴봅니다.** 메모리와 저장 공간이 얼마나 남았는지, 어떤 앱이 있는지 봅니다.
2. **무엇을 쓰는지 묻습니다.** 쓰는 앱은 그대로 둡니다. 나머지는 무엇을 하는 앱인지, 끄면 무엇이 아쉬울지 설명합니다.
3. **승인해야 끕니다.** 한 번에 최대 10개, 하나하나 이름을 밝힙니다.
4. **마지막으로 다시 확인합니다.** 홈 화면, 키보드, 스트리밍이 모두 잘 되어야 다음 차례로 넘어갑니다.

직접 고른 앱과 넉넉한 메모리가 남습니다. 나머지는 지우지 않고 꺼 두었을 뿐이라, 언제든 다시 켤 수 있습니다.

<p align="center">
  <img src="../../docs/images/addons-light.ko.webp" width="720" alt="남은 메모리가 적은 TV의 보고서와 이를 정리하는 애드온">
</p>
<p align="center">
  <img src="../../docs/images/approve-light.ko.webp" width="720" alt="승인을 기다리는 AI의 변경 요청">
</p>

## 작동 방식

Orrery만 열면 됩니다. 나머지는 알아서 설치하고, 업데이트가 있으면 알려 주고, 기기를 더할 때마다 차근차근 안내합니다.

<p align="center"><img src="../../docs/images/parts.ko.svg" alt="Studio PC의 Orrery가 스트리밍 엔진, 내 AI, 로컬 네트워크, Tailscale, 각 기기의 Moonlight를 잇는다"></p>

- [Vibepollo](https://github.com/Nonary/Vibepollo): PC의 스트리밍 엔진
- [Moonlight](https://moonlight-stream.org): 각 기기의 앱
- [Tailscale](https://tailscale.com): 원격 연결

## 설치

요구 사항: 64비트 Intel 또는 AMD 프로세서의 Windows 10 또는 11, 하드웨어 동영상 인코더가 있는 그래픽 카드. 지금은 Windows만 지원하며, 앞으로 다른 운영 체제가 추가될 수 있습니다.

1. [최신 릴리스](https://github.com/connect-orrery/orrery/releases/latest)에서 `OrrerySetup.exe`를 내려받아 실행합니다. SmartScreen이 나타나면 **추가 정보**, **실행** 순서로 선택합니다.
2. 안내에 따라 설정합니다. 스트리밍 엔진이 설치되고, 원격 연결을 원하면 Tailscale도 설치됩니다.
3. **기기 추가** 버튼을 누르고 기기에 맞는 단계를 따릅니다.

> [!TIP]
> 이미 Sunshine, Apollo, Vibepollo를 쓰고 있나요? 페어링된 기기는 그대로 유지됩니다. Orrery는 Vibepollo를 사용하며, 나머지 둘은 Vibepollo로 바꿉니다.

### AI에게 설치 맡기기

Claude Code, Codex, Cursor처럼 내 PC에서 명령을 실행할 수 있는 AI에 붙여넣으세요.

```text
이 Windows PC에 Orrery를 설치하는 걸 도와줘. 먼저 아래 안내서를 읽고 차례대로 진행해 줘. 각 단계를 실행하기 전에 무엇을 하는지 알려 줘.

https://connect-orrery.github.io/orrery/install.md
```

## 보안

Orrery에는 계정도 원격 분석도 없습니다. 네트워크 노출 범위, 권한, 다운로드 검증 방법은 [SECURITY.md](../../SECURITY.md)를 참고하세요.

## 기여

버그 신고와 아이디어는 [Issues](https://github.com/connect-orrery/orrery/issues)에, 애드온과 번역은 풀 리퀘스트로 보내 주세요. [CONTRIBUTING.md](../../CONTRIBUTING.md)를 참고하세요.

## 라이선스

[Apache License 2.0](../../LICENSE)

<p align="center"><a href="https://github.com/connect-orrery/orrery"><img src="../../docs/images/star.svg" width="44" alt=""></a><br>Orrery가 도움이 되었다면 GitHub에서 별을 눌러 주세요. 다른 사람들이 찾기 쉬워집니다.</p>
<p align="center"><a href="https://buymeacoffee.com/c6c6not"><img src="../../docs/images/coffee.svg" width="44" alt=""></a><br>Orrery는 지금도, 앞으로도 무료입니다. <a href="https://buymeacoffee.com/c6c6not">커피 한 잔이나 토큰 몇 개 후원하기</a></p>
