# Riverty for thefruit

코볼위키에서 사용하는 [thefruit](https://github.com/square3ang/the-fruit)용 Go `html/template` 스킨입니다. Riverty의 파란 탐색 막대와 최근 변경 사이드바를 유지하고, 문서와 토론에서 관리 작업으로 바로 이동할 수 있게 구성했습니다.

## 연결

엔진의 `KOBALL_SKIN`을 이 저장소의 루트로 지정합니다. 엔진은 `templates/*.html`을 한 번에 파싱하고 `assets/`만 `/assets/`로 제공합니다. 별도 빌드나 외부 폰트, 브라우저 스크립트가 필요 없습니다.

- 템플릿 함수: `path` (`url.PathEscape`), `date` (`time.Time`을 한국 시각 문자열로 변환).
- 진입점: `read`, `edit`, `history`, `revert`, `recent`, `search`, `error`, `login`, `admin`, `discuss`, `thread`.
- 엔진은 요청마다 읽기 권한을 검사한 결과만 넘기고, `.HTML`에는 검증된 위키 렌더러의 결과만 `template.HTML`로 제공합니다. 모든 변경 요청에서 권한과 CSRF 토큰을 서버가 검증해야 합니다.
- 독립 검사: 스킨 루트에서 `go test skin_test.go`.

## 출처 및 라이선스

2026-12-31, 코볼위키 기여자들이 [Riverty](https://github.com/square3ang-lab/thetree-skin-riverty) 스킨을 Go 템플릿과 CSS로 다시 작성했습니다. 원작은 [Librewiki](https://librewiki.net/)의 [Liberty Skin](https://gitlab.com/librewiki/Liberty-MW-Skin)입니다.

스킨은 [GNU GPL 버전 3](LICENSE)을 따릅니다. 위키 문서 및 업로드 파일의 이용 조건은 별도입니다. 기존 엔진의 소스, 번들 폰트 및 외부 UI 라이브러리는 포함하지 않습니다.
