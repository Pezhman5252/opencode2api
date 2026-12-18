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

func TestConfigAdvancedFieldsPresent(t *testing.T) {
	html, err := Assets.ReadFile("index.html")
	if err != nil {
		t.Fatalf("read index.html: %v", err)
	}
	fields := []string{
		"c-up-anon",
		"c-proxy-bindings",
		"c-anonymous-backoff-enabled",
		"c-anonymous-backoff-threshold",
		"c-anonymous-backoff-base",
		"c-anonymous-backoff-max",
		"c-prompt-env-enabled",
		"c-prompt-env-workdir",
		"c-prompt-env-workspace",
		"c-prompt-env-platform",
		"c-prompt-env-git",
		"c-max-anonymous-exits",
		"c-free-tier-block",
	}
	for _, id := range fields {
		if count := strings.Count(string(html), `id="`+id+`"`); count != 1 {
			t.Errorf("index.html id %q appears %d times, want exactly 1", id, count)
		}
	}
}

func TestConfigAdvancedFieldsWired(t *testing.T) {
	js, err := Assets.ReadFile("js/pages/config.js")
	if err != nil {
		t.Fatalf("read js/pages/config.js: %v", err)
	}
	source := string(js)
	required := []string{
		`$("#c-up-anon").value = value.upstream.anonymous || "";`,
		`anonymous: $("#c-up-anon").value.trim(),`,
		`const promptEnvironment = value.upstream.prompt_environment;`,
		`prompt_environment: promptEnvironmentInput(),`,
		`const backoff = value.models.anonymous_backoff;`,
		`anonymous_backoff: anonymousBackoffInput(),`,
		`$("#c-max-anonymous-exits").value = value.performance.max_anonymous_exits || 0;`,
		`max_anonymous_exits: numberValue("#c-max-anonymous-exits"),`,
		`$("#c-free-tier-block").value = value.performance.free_tier_block_seconds || 0;`,
		`free_tier_block_seconds: numberValue("#c-free-tier-block"),`,
		`$("#c-proxy-bindings").value = JSON.stringify(value.proxy_bindings || {}, null, 2);`,
		`proxy_bindings: jsonObjectValue(`,
		`$("#c-anonymous-backoff-enabled").addEventListener("change", syncOptionalFields);`,
		`$("#c-prompt-env-enabled").addEventListener("change", syncOptionalFields);`,
		`title: name === "zen_keys" || name === "go_keys" ? item.id : undefined,`,
	}
	for _, needle := range required {
		if !strings.Contains(source, needle) {
			t.Errorf("js/pages/config.js is missing advanced config wiring: %s", needle)
		}
	}
}

func TestConfigAdvancedFieldTranslations(t *testing.T) {
	i18n, err := Assets.ReadFile("js/i18n.js")
	if err != nil {
		t.Fatalf("read js/i18n.js: %v", err)
	}
	source := string(i18n)
	keys := []string{
		"config.upstream.anonymous",
		"config.upstream.anonymousHint",
		"config.upstream.anonymousBackoff",
		"config.upstream.anonymousBackoffHint",
		"config.upstream.anonymousBackoffThreshold",
		"config.upstream.anonymousBackoffBase",
		"config.upstream.anonymousBackoffMax",
		"config.promptEnv.title",
		"config.promptEnv.caption",
		"config.promptEnv.enabled",
		"config.promptEnv.warning",
		"config.promptEnv.workingDirectory",
		"config.promptEnv.workspaceRoot",
		"config.promptEnv.platform",
		"config.promptEnv.platform.unknown",
		"config.promptEnv.isGitRepo",
		"config.promptEnv.git.unknown",
		"config.proxy.bindings",
		"config.proxy.bindingsHint",
		"config.proxy.bindingsInvalid",
		"config.performance.maxAnonymousExits",
		"config.performance.maxAnonymousExitsHint",
		"config.performance.freeTierBlock",
		"config.performance.freeTierBlockHint",
	}
	for _, key := range keys {
		if count := strings.Count(source, `"`+key+`":`); count != 3 {
			t.Errorf("i18n key %q appears %d times, want en/vi/it (3)", key, count)
		}
	}
}
