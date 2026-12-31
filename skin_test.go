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
		"date": func(ts time.Time) string { return ts.Format("2006-01-02 15:04:05") },
	}).ParseGlob("templates/*.html"))
	type data = map[string]any
	now := time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC)
	doc := data{"Title": "도움말:편집/연습", "Rev": 8, "Time": now, "Author": "편집자", "Text": "</textarea><script>bad()</script>"}
	thread := data{"Title": doc["Title"], "ID": "abc", "Time": now, "Topic": "문서 정리", "Author": "편집자"}
	view := data{
		"Site": "코볼위키", "Title": doc["Title"], "Doc": doc, "Rows": []data{doc}, "Recent": []data{doc},
		"HTML": template.HTML(`<h2 class="wiki-heading">편집 방법</h2><p>본문에서 바꿀 부분을 찾고 편집 요약을 남겨 주세요.</p>`),
		"CSRF": "test-token", "User": data{"Name": "운영자", "Admin": true}, "CanEdit": true, "CanDiscuss": true,
		"Base": 6, "Threads": []data{thread}, "Comments": []data{doc}, "Action": "protect", "Target": doc["Title"],
		"Audit": []data{{"Action": "block", "Time": now, "Until": time.Time{}, "Actor": "운영자", "Target": "사용자", "Reason": "문서 훼손"}},
	}
	for _, page := range strings.Fields("read edit history revert recent search error login admin discuss thread") {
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
	}
}
