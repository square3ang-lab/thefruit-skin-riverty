package skin

import (
	"bytes"
	"html/template"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestPages(t *testing.T) {
	tmpl := template.Must(template.New("").Funcs(template.FuncMap{
		"path": url.PathEscape,
		"date": func(ts time.Time) string { return ts.In(time.FixedZone("KST", 9*3600)).Format("2006-01-02 15:04:05") },
	}).ParseGlob("templates/*.html"))
	type data = map[string]any
	now := time.Date(2026, 12, 31, 15, 8, 6, 0, time.UTC)
	doc := data{"Title": "도움말:편집/연습", "ID": "v8", "Rev": 8, "Time": now, "Author": "편집자", "Text": "</textarea><script>bad()</script>"}
	old := data{"Title": doc["Title"], "ID": "v7", "Rev": 7, "Time": now, "Author": "편집자", "Delta": "+1"}
	thread := data{"Title": doc["Title"], "ID": "abc", "Time": now, "Topic": "문서 정리", "Author": "편집자"}
	view := data{
		"Site": "예시위키", "Title": doc["Title"], "Doc": doc, "Rows": []data{doc}, "Recent": []data{doc},
		"Head": 8, "Selected": 8, "Previous": 7, "Old": old, "CanRevert": true, "ShowRevert": true,
		"Logo": "/logos/default.png", "LogoDark": "https://example.org/dark.png",
		"HTML":       template.HTML(`<h2 class="wiki-heading">편집 방법</h2><p>본문에서 바꿀 부분을 찾고 편집 요약을 남겨 주세요.</p>`),
		"EditNotice": template.HTML(`<p>출처를 적어 주세요.</p>`),
		"CSRF":       "test-token", "User": data{"ID": "admin", "Name": "운영자", "Admin": true}, "CanEdit": true, "CanDiscuss": true,
		"CanChangePassword": true, "CanGrant": true, "Member": data{"Name": "편집자"}, "Enabled": true,
		"Titles": []string{"도움말:문서"}, "CanMove": true, "CanDelete": true, "Older": 3, "CanHideRevision": true,
		"Base": 6, "Threads": []data{thread}, "Comments": []data{doc}, "Action": "protect", "Target": doc["Title"],
		"CheckedAt": now, "Started": now,
		"Request": data{"Created": now, "Author": doc["Author"], "Status": "open"},
		"Audit":   []data{{"Action": "block", "Time": now, "Until": time.Time{}, "Actor": "운영자", "Target": "사용자", "Reason": "문서 훼손"}},
	}
	view["SiteNotice"], view["PageNotice"], view["CopyrightText"] = "<전역>", "<안내>", "<저작권>"
	for _, page := range strings.Fields("read edit history revert recent search error login signup admin manage developer config discuss mypage blockHistory starred acl upload changeTitle diff special license newRequest editRequest editRequests batchRevert authors contributions thread") {
		view["Page"] = page
		if page == "history" {
			view["Rows"] = []data{doc, old}
		} else {
			view["Rows"] = []data{doc}
		}
		developer := page == "developer" || page == "config"
		view["User"].(data)["Developer"] = developer
		if page == "thread" {
			view["Thread"] = thread
		}
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, page, view); err != nil {
			t.Fatal(page, err)
		}
		html := buf.String()
		if page == "history" {
			for _, want := range []string{`name="from"`, `name="olduuid" value="v7" checked`, `name="uuid" value="v8" checked`, `>보기</a>`, `>RAW</a>`, `>Blame</a>`, `>비교</a>`, `?uuid=v7" aria-label="r7 이 리비전으로 되돌리기"`} {
				if !strings.Contains(html, want) {
					t.Errorf("history missing %s", want)
				}
			}
			if strings.Count(html, `href="/revert/`) != 1 {
				t.Error("only earlier revisions can be restored")
			}
		}
		if page == "revert" && (!strings.Contains(html, `name="uuid" value="v8"`) || !strings.Contains(html, `name="base" value="6"`)) {
			t.Error("restore must preserve target and current revision")
		}
		if page == "diff" && (!strings.Contains(html, `?uuid=v7">r7로 되돌리기`) || strings.Contains(html, `?uuid=v8">r8로 되돌리기`)) {
			t.Error("comparison must offer the older revision, never the head")
		}
		if page == "read" {
			for _, want := range []string{`>문서 도구 `, `id="doc-tools"`, "원문 보기", "역링크", "줄별 기여자", "접근 권한", "편집 요청 목록", "보호 설정"} {
				if !strings.Contains(html, want) {
					t.Errorf("missing document tool: %s", want)
				}
			}
		}
		for _, text := range []string{"&lt;전역&gt;", "&lt;안내&gt;", "&lt;저작권&gt;"} {
			if !strings.Contains(html, text) {
				t.Errorf("%s: missing escaped notice %s", page, text)
			}
		}
		if !strings.Contains(html, `href="https://github.com/square3ang/the-fruit"`) ||
			!strings.Contains(html, `href="https://github.com/square3ang-lab/thefruit-skin-riverty"`) {
			t.Fatalf("%s: missing source links", page)
		}
		if strings.Contains(html, "<script>") || strings.Contains(html, "ZgotmplZ") || strings.Count(html, "<h1") != 1 ||
			strings.Count(html, `method="post"`) != strings.Count(html, `name="csrf" value="test-token"`) {
			t.Fatal(page, html)
		}
		for _, path := range []string{`href="/move/`, `href="/delete/`} {
			if (page == "edit" || page == "read") && strings.Contains(html, path) != (page == "edit") {
				t.Errorf("%s: wrong placement for %s", page, path)
			}
		}
		if page == "edit" && !strings.Contains(html, `name="base" value="6"`) {
			t.Fatal("lost edit base")
		}
		notice := strings.Index(html, `<p>출처를 적어 주세요.</p>`)
		if page == "edit" && (notice < 0 || notice >= strings.Index(html, `id="editor"`)) {
			t.Fatal("expected rendered notice above editor")
		}
		if page != "edit" && notice >= 0 {
			t.Fatalf("%s: unexpected edit notice", page)
		}
		for _, want := range []string{`src="/logos/default.png"`, `srcset="https://example.org/dark.png"`, `href="/assets/motion.css"`, `src="/assets/motion.js" defer`, `href="/assets/forms.css"`, `href="/assets/tools.css"`, `src="/assets/tools.js" defer`, `href="/Upload"`} {
			if !strings.Contains(html, want) {
				t.Errorf("%s: missing %s", page, want)
			}
		}
		header, _, _ := strings.Cut(html, `</header>`)
		for _, target := range []string{"grant", "manage_account", "login_history", "batch_revert", "audit_log", "config", "developer"} {
			if strings.Contains(header, `href="/admin/`+target+`"`) != developer {
				t.Errorf("%s: wrong navigation for %s", page, target)
			}
		}
		for _, kind := range []string{"document", "discuss", "edit_request"} {
			if !strings.Contains(header, `href="/contribution/admin/`+kind+`"`) {
				t.Errorf("%s: missing %s contribution", page, kind)
			}
		}
		if page == "changeTitle" && !strings.Contains(html, `name="confirm" value="1" required`) {
			t.Fatal("missing delete confirmation")
		}
		if strings.Contains(header, `href="/developer"`) || strings.Count(header, `href="/admin/developer"`) > 1 {
			t.Errorf("%s: wrong developer navigation", page)
		}
		if strings.Contains(html, `<aside `) != (page == "read") || strings.Count(header, `href="/admin"`) != 1 {
			t.Errorf("%s: unexpected sidebar or admin navigation", page)
		}
		if page == "read" && (!strings.Contains(html, `>01-01 00:08</time>`) || !strings.Contains(html, `href="/raw/`+url.PathEscape(doc["Title"].(string))+`?rev=8"`)) {
			t.Error("missing recent time or revision link")
		}
		for _, asset := range []string{`href="/assets/footnotes.css"`, `src="/assets/footnotes.js" defer`} {
			if strings.Contains(html, asset) != (page == "read" || page == "edit" || page == "newRequest" || page == "editRequest" || page == "developer") {
				t.Errorf("%s: unexpected inclusion of %s", page, asset)
			}
		}
		if page == "recent" && !strings.Contains(html, `>2027-01-01 00:08:06</time>`) {
			t.Fatal("missing KST timestamp")
		}
		if page == "admin" && (!strings.Contains(html, `name="logo_dark"`) || !strings.Contains(html, `value="grant_admin"`)) {
			t.Fatal("missing admin controls")
		}
		if page == "blockHistory" && strings.Contains(html, "문서 훼손") {
			t.Fatal("public history exposed a private reason")
		}
	}
	view["Page"], view["User"] = "edit", data{"ID": "reader", "Name": "독자"}
	view["ShowMove"], view["ShowDelete"] = true, true
	view["CanMove"], view["CanDelete"], view["CanEdit"] = false, false, false
	var restricted bytes.Buffer
	if err := tmpl.ExecuteTemplate(&restricted, "edit", view); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"문서 이동 권한 확인", "문서 삭제 권한 확인"} {
		if !strings.Contains(restricted.String(), action) || strings.Contains(restricted.String(), `href="/move/`) || strings.Contains(restricted.String(), `href="/delete/`) {
			t.Fatalf("expected ACL link for %s", action)
		}
	}
	guest := data{"Site": "예시위키", "Doc": doc, "Title": doc["Title"], "EditPath": "/edit/도움말:편집/연습"}
	for _, page := range []string{"read", "edit"} {
		guest["Page"] = page
		var out bytes.Buffer
		if err := tmpl.ExecuteTemplate(&out, page, guest); err != nil {
			t.Fatal(err)
		}
		html := out.String()
		if strings.Contains(html, `href="/admin`) || strings.Contains(html, `href="/developer"`) || strings.Contains(html, `> 저장</button>`) || strings.Contains(html, "<script>") {
			t.Fatal("unexpected guest controls or unsafe text")
		}
		if page == "read" && !strings.Contains(html, `href="/edit/`) ||
			page == "edit" && (!strings.Contains(html, `id="draft-login"`) || !strings.Contains(html, `type="hidden" name="action" value="preview"`)) {
			t.Fatal("missing guest editor or login")
		}
	}
}
