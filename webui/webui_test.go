package webui

import (
	"regexp"
	"strings"
	"testing"
)

func TestConfigFormTabsDoNotSubmit(t *testing.T) {
	index, err := Assets.ReadFile("index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	html := string(index)
	start := strings.Index(html, `<form id="config-form"`)
	if start < 0 {
		t.Fatal("index.html is missing the config form")
	}
	form := html[start:]
	end := strings.Index(form, "</form>")
	if end < 0 {
		t.Fatal("config form is not closed")
	}
	form = form[:end]

	tags := regexp.MustCompile(`<button\b[^>]*\bdata-tab="[^"]+"[^>]*>`).FindAllString(form, -1)
	if len(tags) == 0 {
		t.Fatal("config form has no tab buttons")
	}
	for _, tag := range tags {
		if !regexp.MustCompile(`\btype="button"`).MatchString(tag) {
			t.Errorf("config tab button would submit the form: %s", tag)
		}
	}
}

func TestTabsClipVerticalOverflow(t *testing.T) {
	css, err := Assets.ReadFile("css/components.css")
	if err != nil {
		t.Fatalf("read css/components.css: %v", err)
	}
	match := regexp.MustCompile(`(?s)\.tabs\s*\{([^}]*)\}`).FindStringSubmatch(string(css))
	if match == nil {
		t.Fatal("components.css is missing the .tabs rule")
	}
	block := match[1]
	if !strings.Contains(block, "overflow-x: auto;") || !strings.Contains(block, "overflow-y: hidden;") {
		t.Errorf(".tabs must scroll horizontally and clip vertically: %s", block)
	}
}
