package skin

import (
	"encoding/xml"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestIconSprite(t *testing.T) {
	data, err := os.ReadFile("assets/icons.svg")
	if err != nil {
		t.Fatal(err)
	}
	var svg struct {
		XMLName xml.Name `xml:"http://www.w3.org/2000/svg svg"`
		Symbols []struct {
			ID      string `xml:"id,attr"`
			ViewBox string `xml:"viewBox,attr"`
			Fill    string `xml:"fill,attr"`
			Path    struct {
				D string `xml:"d,attr"`
			} `xml:"path"`
		} `xml:"symbol"`
	}
	if err := xml.Unmarshal(data, &svg); err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]bool)
	for _, s := range svg.Symbols {
		if ids[s.ID] || s.ID == "" || s.ViewBox == "" || s.Fill != "currentColor" || s.Path.D == "" {
			t.Errorf("duplicate or invalid symbol %q", s.ID)
		}
		ids[s.ID] = true
	}
	// Include conditional branches that the page fixtures may never render.
	call := regexp.MustCompile(`(?:\{\{-?\s*template\s+"icon"\s+"|/assets/icons\.svg#)([^"{]*)"`)
	files, err := filepath.Glob("templates/*.html")
	if err != nil {
		t.Fatal(err)
	}
	refs := 0
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range call.FindAllStringSubmatch(string(src), -1) {
			refs++
			if id := match[1]; !ids[id] {
				t.Errorf("%s references missing icon %q", file, id)
			}
		}
	}
	if refs == 0 {
		t.Fatal("no icon references found in templates")
	}
	t.Logf("checked %d references against %d symbols", refs, len(ids))
}
