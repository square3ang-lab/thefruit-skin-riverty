# Riverty for thefruit

[thefruit](https://github.com/square3ang/the-fruit)용 Go `html/template` 스킨입니다. Riverty의 파란 탐색 막대에서 문서 검색, 최근 변경, 토론과 파일 올리기로 이동할 수 있습니다. 최근 변경 시각은 한국 표준시로 표시합니다.

## 연결

엔진의 `KOBALL_SKIN`을 이 저장소의 루트로 지정합니다. 엔진은 `templates/*.html`을 한 번에 파싱하고 `assets/`만 `/assets/`로 제공합니다. 별도 빌드나 외부 폰트는 필요 없습니다.

`KOBALL_SITE`에 위키 이름을, `KOBALL_LOGO`와 `KOBALL_LOGO_DARK`에 기본 로고와 다크 모드 로고 주소를 설정합니다. 관리자는 **도구 → 위키 관리 → 로고 설정**에서 변경할 수 있습니다. 저장한 값이 환경 변수보다 우선합니다. 두 주소를 비워 저장하면 위키 이름이 표시됩니다.

기본 테마는 기기 설정을 따릅니다. **도구 → 테마**에서 라이트나 다크를 선택하면 `assets/theme.js`가 브라우저의 `localStorage`에 선택을 저장합니다.

비로그인 편집자가 **로그인 후 저장**을 누르면 `assets/draft.js`가 현재 탭의 `sessionStorage`에 초안을 보관합니다. 10분 안에 같은 문서로 돌아오면 초안을 불러옵니다. 기준 판이 바뀌면 별도로 표시합니다. 게시하려면 내용을 확인하고 저장을 눌러야 합니다.

- 템플릿 함수: `path` (`url.PathEscape`), `date` (`time.Time`을 한국 시각 문자열로 변환).
- 화면별 템플릿: `wiki.html`(읽기·편집·검색), `documents.html`(비교·이동·삭제·특수 문서), `upload.html`(파일), `admin.html`(계정·관리·토론). 공통 탐색과 아이콘은 `layout.html`에 있습니다.
- 엔진은 요청마다 읽기 권한을 검사한 결과만 넘기고, `.HTML`에는 검증된 위키 렌더러의 결과만 `template.HTML`로 제공합니다. 모든 변경 요청에서 권한과 CSRF 토큰을 서버가 검증해야 합니다.
- 독립 검사: 스킨 루트에서 `go test *_test.go`.

## 출처 및 라이선스

2026-12-31, [Riverty](https://github.com/square3ang-lab/thetree-skin-riverty) 스킨을 Go 템플릿과 CSS로 다시 작성했습니다. 원작은 [Librewiki](https://librewiki.net/)의 [Liberty Skin](https://gitlab.com/librewiki/Liberty-MW-Skin)입니다.

`assets/icons.svg`는 Fonticons, Inc.의 Font Awesome Free 6.7.2 아이콘을 SVG 스프라이트로 묶은 파일입니다. [CC BY 4.0과 출처](assets/icons.LICENSE)를 함께 배포하세요.

스킨은 [GNU GPL 버전 3](LICENSE)을 따릅니다. 위키 문서 및 업로드 파일의 이용 조건은 별도입니다. 기존 엔진의 소스, 번들 폰트 및 외부 UI 라이브러리는 포함하지 않습니다.
