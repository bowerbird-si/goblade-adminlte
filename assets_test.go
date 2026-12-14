package adminlte

import (
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
)

func TestAssetPresets(t *testing.T) {
	plugins := PluginPresets()
	var names []string
	for _, p := range plugins {
		names = append(names, p.Key)
		if p.Active || len(p.Files) == 0 {
			t.Fatalf("unexpected preset: %+v", p)
		}
	}
	want := []string{"Datatables", "DatatablesButtons", "Select2", "TomSelect", "Tabulator", "Flatpickr", "Quill",
		"NoUiSlider", "Chartjs", "Sweetalert2", "Pace"}
	if !slices.Equal(names, want) {
		t.Fatalf("preset names/order: %v", names)
	}
	dormant := plugins.Resolve(nil, false, "4.10", AssetHost{})
	if len(dormant.CSS)+len(dormant.JS) != 0 {
		t.Fatal("plugin presets must be opt-in")
	}
	selected := plugins.Resolve(map[string]PluginActivation{"Select2": Enable}, true, "4.10", AssetHost{})
	if len(selected.CSS) != 2 || len(selected.JS) != 1 ||
		selected.CSS[1].URL.raw != "https://cdn.jsdelivr.net/npm/admin-lte@4.10/dist/css/adminlte-select2.rtl.min.css" {
		t.Fatalf("unexpected Select2 files: %+v", selected)
	}
	plugins[0].Files[0].Location = "/mutated"
	if PluginPresets()[0].Files[0].Location == "/mutated" {
		t.Fatal("preset mutated shared state")
	}
}

func TestAssetManifest(t *testing.T) {
	digest := "sha256-" + strings.Repeat("A", 43) + "="
	config := DefaultAssetConfig()
	page := config.Page(false, "v4.10.4", AssetHost{})
	if len(page.CSS) != 4 || len(page.JS) != 3 ||
		!strings.Contains(page.CSS[0].URL.raw, "/@fontsource/") ||
		!strings.Contains(page.CSS[1].URL.raw, "/overlayscrollbars@") ||
		!strings.Contains(page.CSS[2].URL.raw, "/bootstrap-icons@") ||
		!strings.Contains(page.CSS[3].URL.raw, "/admin-lte@4.10/") ||
		!strings.Contains(page.JS[0].URL.raw, "/overlayscrollbars@") ||
		!strings.Contains(page.JS[1].URL.raw, "/bootstrap@") ||
		!strings.Contains(page.JS[2].URL.raw, "/admin-lte@4.10/") {
		t.Fatalf("unexpected core assets: %+v", page)
	}
	plugins := Plugins{{Key: "app", Active: true, Files: []PluginFile{
		{Type: "js", Location: `https://assets.test/main.js?a="quoted"&b=1`, Integrity: digest, Defer: true},
		{Type: "js", Location: "https://assets.test/js.js", Integrity: digest + `" style="`},
		{Type: "js", Location: "/bad-cors.js", Integrity: digest, CrossOrigin: `anonymous" invalid="`},
		{Type: "css", Local: true, Location: "%2e%2e/private"},
		{Type: "css", Local: true, Location: "app.css"},
		{Type: "css", Location: "http://insecure.test/app.css"},
		{Type: "css", Location: "javascript:alert(1)"},
	}}}
	var resolved []string
	host := AssetHost{URL: func(path string) string {
		resolved = append(resolved, path)
		return "data:text/html,invalid"
	}}
	selected := plugins.Resolve(nil, false, "4.10", host)
	if len(resolved) != 1 || resolved[0] != "app.css" || len(selected.JS) != 1 || len(selected.CSS) != 0 {
		t.Fatalf("invalid files accepted: %+v, local looked up: %v", selected, resolved)
	}
	if selected.JS[0].CrossOrigin != "anonymous" || !selected.JS[0].Defer {
		t.Fatalf("unexpected metadata: %+v", selected.JS[0])
	}
	engine := goblade.NewEnvironment(Option())
	out, err := engine.Render("adminlte::master", object{"core_assets": page, "plugin_assets": selected,
		"theme_init_url": "/theme.js", "script_url": "javascript:bad()"})
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{`src="/theme.js"`, ` integrity="` + digest + `"`, ` crossorigin="anonymous"`, "&amp;b=1"} {
		if !strings.Contains(out, needle) {
			t.Fatalf("missing %q in %s", needle, out)
		}
	}
	if strings.Contains(out, "javascript:") || strings.Contains(out, `"quoted"`) ||
		strings.Index(out, "/theme.js") > strings.Index(out, "/@fontsource/") {
		t.Fatal("unsafe or out-of-order asset output")
	}
}

func TestAssetOverrides(t *testing.T) {
	config := DefaultAssetConfig()
	config.Mode = "cdn"
	config.AdminLTEVersion = "bad version"
	config.Local = map[string]*string{"adminlte_css": nil}
	if got := config.Resolve("adminlte_css", false, "4.10.4", AssetHost{}); got.raw != "" {
		t.Fatalf("unsafe substituted URL: %q", got)
	}
	if got := config.Resolve("adminlte_js", false, "4.10.4", AssetHost{}); got.raw != "/vendor/adminlte/dist/js/adminlte.min.js" {
		t.Fatalf("expected local fallback: %q", got)
	}
	for _, version := range []string{"", "dev", "4.", "stable.10"} {
		if got := DefaultAssetConfig().Version(version); got != "4.8" {
			t.Fatalf("version for %q = %s", version, got)
		}
	}
}
