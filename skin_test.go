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
	doc := data{"Title": "도움말:편집/연습", "Rev": 8, "Time": now, "Author": "편집자", "Text": "</textarea><script>bad()</script>"}
	thread := data{"Title": doc["Title"], "ID": "abc", "Time": now, "Topic": "문서 정리", "Author": "편집자"}
	view := data{
		"Site": "예시위키", "Title": doc["Title"], "Doc": doc, "Rows": []data{doc}, "Recent": []data{doc},
		"Logo": "/logos/default.png", "LogoDark": "https://example.org/dark.png",
		"HTML":       template.HTML(`<h2 class="wiki-heading">편집 방법</h2><p>본문에서 바꿀 부분을 찾고 편집 요약을 남겨 주세요.</p>`),
		"EditNotice": template.HTML(`<p>출처를 적어 주세요.</p>`),
		"CSRF":       "test-token", "User": data{"ID": "admin", "Name": "운영자", "Admin": true}, "CanEdit": true, "CanDiscuss": true,
		"CanChangePassword": true, "CanGrant": true, "Member": data{"Name": "편집자"}, "Enabled": true,
		"Titles": []string{"도움말:문서"}, "CanMove": true, "CanDelete": true, "Older": 3, "CanHideRevision": true,
		"Base": 6, "Threads": []data{thread}, "Comments": []data{doc}, "Action": "protect", "Target": doc["Title"],
		"Audit": []data{{"Action": "block", "Time": now, "Until": time.Time{}, "Actor": "운영자", "Target": "사용자", "Reason": "문서 훼손"}},
	}
	for _, page := range strings.Fields("read edit history revert recent search error login signup admin discuss mypage blockHistory starred acl upload changeTitle diff special license requestEdit batchRevert authors contributions thread") {
		view["Page"] = page
		if page == "thread" {
			view["Thread"] = thread
		}
		var buf bytes.Buffer
		if err := tmpl.ExecuteTemplate(&buf, page, view); err != nil {
			t.Fatal(page, err)
		}
		html := buf.String()
		if !strings.Contains(html, `href="https://github.com/square3ang/the-fruit"`) ||
			!strings.Contains(html, `href="https://github.com/square3ang-lab/thefruit-skin-riverty"`) {
			t.Fatalf("%s: missing source links", page)
		}
		if strings.Contains(html, "<script>") || strings.Contains(html, "ZgotmplZ") || strings.Count(html, "<h1") != 1 ||
			strings.Count(html, `method="post"`) != strings.Count(html, `name="csrf" value="test-token"`) {
			t.Fatal(page, html)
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
		for _, want := range []string{`src="/logos/default.png"`, `srcset="https://example.org/dark.png"`, `>01-01 00:08</time>`, `href="/Upload"`} {
			if !strings.Contains(html, want) {
				t.Errorf("%s: missing %s", page, want)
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
	guest := data{"Site": "예시위키", "Doc": doc, "Title": doc["Title"], "EditPath": "/edit/도움말:편집/연습"}
	for _, page := range []string{"read", "edit"} {
		guest["Page"] = page
		var out bytes.Buffer
		if err := tmpl.ExecuteTemplate(&out, page, guest); err != nil {
			t.Fatal(err)
		}
		html := out.String()
		if strings.Contains(html, `href="/admin`) || strings.Contains(html, `> 저장</button>`) || strings.Contains(html, "<script>") {
			t.Fatal("unexpected guest controls or unsafe text")
		}
		if page == "read" && !strings.Contains(html, `href="/edit/`) ||
			page == "edit" && (!strings.Contains(html, `id="draft-login"`) || !strings.Contains(html, `type="hidden" name="action" value="preview"`)) {
			t.Fatal("missing guest editor or login")
		}
	}
}
