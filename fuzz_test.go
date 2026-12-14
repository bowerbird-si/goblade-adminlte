package adminlte

import (
	"net/url"
	"strings"
	"testing"
)

func FuzzURL(f *testing.F) {
	for _, seed := range []string{"/reports?weekly=1", "//outside.test", `/\outside.test`, "#main",
		"https://assets.test/main.js", "javascript:bad()", "http://user@assets.test", "///outside.test", "/%2fother.test"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		safe, err := ParseURL(raw)
		if err == nil {
			if safe.String() != raw || strings.HasPrefix(raw, "//") || strings.Contains(raw, "\\") {
				t.Fatalf("accepted unsafe URL %q", raw)
			}
		}
		if !rootedAction(raw) {
			return
		}
		base, _ := url.Parse("https://dashboard.test")
		action, err := base.Parse(raw)
		// Browser paths may accept percent escapes that net/url rejects.
		if err == nil && (action.Scheme != base.Scheme || action.Host != base.Host || action.Fragment != "") {
			t.Fatalf("auth action left the current origin: %q", raw)
		}
	})
}

func FuzzMenuInputs(f *testing.F) {
	f.Add(`[{"text":"Home","url":"/","data":{"foo":"bar"}}]`, "regex:/^reports$/")
	f.Add(`[{"text":"Private","can":"view","url":"/private"}]`, "reports/*")
	f.Add(`["Header", {"text":"Reports","submenu":[]}]`, "regex:/[/")
	f.Fuzz(func(t *testing.T, raw, pattern string) {
		menu, err := ParseMenu([]byte(raw))
		if err == nil {
			for _, entry := range menu.Compile("/reports", false, Bindings{}).Items() {
				if href := entry.Href.String(); href != "" {
					if _, err := ParseURL(href); err != nil {
						t.Fatalf("compiled invalid URL %q", href)
					}
				}
			}
		}
		probe := MenuBuilder{
			{Text: "Restricted", Active: ActiveRule{Patterns: []string{pattern}}, Can: []string{"view"}},
			{Text: "Visible", Active: ActiveRule{Patterns: []string{pattern}}},
		}
		if items := probe.Compile("/reports", false, Bindings{}).Items(); len(items) != 1 || items[0].Text != "Visible" {
			t.Fatal("missing gate allowed a restricted item")
		}
	})
}
