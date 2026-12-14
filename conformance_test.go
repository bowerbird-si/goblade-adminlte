package adminlte

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"net/url"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
	"golang.org/x/net/html"
)

type object = map[string]any

type fixtureCase struct {
	ID, Fn, Locale, Mode, URL string
	Config                    map[string]json.RawMessage
	Items                     json.RawMessage
	Operations                [][]json.RawMessage
	Allows                    map[string]any
	Sections                  map[string]string
	Topnav, Active, RTL       bool
	LocalAvailable            bool `json:"local_available"`
}

type fixtureResult struct {
	ID  string
	Out json.RawMessage
}

type difference struct {
	PHP, Go json.RawMessage
}

func readJSON(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := decodeMenuValue(data, into); err != nil {
		t.Fatal(err)
	}
}

func TestPHPLayout(t *testing.T) { replay(t, "layout", 8, layoutOutcome) }
func TestPHPMenu(t *testing.T)   { replay(t, "menu", 3, menuOutcome) }
func TestPHPAssets(t *testing.T) { replay(t, "plugins", 13, assetOutcome) }
func TestPHPAuth(t *testing.T)   { replay(t, "auth", 6, authOutcome) }

func replay(t *testing.T, group string, count int, run func(*testing.T, fixtureCase) any) {
	t.Helper()
	var inputs struct{ Cases []fixtureCase }
	var fixtures struct{ Cases []fixtureResult }
	var differences map[string]map[string]difference
	readJSON(t, "testdata/cases/"+group+".json", &inputs)
	readJSON(t, "testdata/conformance/"+group+".json", &fixtures)
	readJSON(t, "testdata/differences.json", &differences)
	diff := differences[group]
	if len(inputs.Cases) != count || len(fixtures.Cases) != count {
		t.Fatalf("%s: expected %d cases, got %d inputs and %d fixtures", group, count, len(inputs.Cases), len(fixtures.Cases))
	}
	expected := make(map[string]json.RawMessage, count)
	for _, f := range fixtures.Cases {
		if _, ok := expected[f.ID]; ok || f.ID == "" || f.Out == nil {
			t.Fatalf("invalid or duplicate PHP fixture %q", f.ID)
		}
		expected[f.ID] = f.Out
	}
	for _, c := range inputs.Cases {
		want, ok := expected[c.ID]
		if !ok {
			t.Fatalf("missing fixture or duplicate input %q", c.ID)
		}
		delete(expected, c.ID)
		pinned, differs := diff[c.ID]
		delete(diff, c.ID)
		t.Run(c.ID, func(t *testing.T) {
			got, err := json.Marshal(run(t, c))
			if err != nil {
				t.Fatal(err)
			}
			if differs {
				assertJSON(t, "PHP baseline", want, pinned.PHP)
				if equalJSON(want, pinned.Go) {
					t.Fatal("remove redundant difference")
				}
				want = pinned.Go
			}
			assertJSON(t, "Go outcome", got, want)
		})
	}
	if len(expected) != 0 || len(diff) != 0 {
		t.Fatalf("unused fixtures or differences: fixtures=%v differences=%v", slices.Collect(maps.Keys(expected)), slices.Collect(maps.Keys(diff)))
	}
}

func equalJSON(a, b []byte) bool {
	var left, right any
	return decodeMenuValue(a, &left) == nil && decodeMenuValue(b, &right) == nil && reflect.DeepEqual(left, right)
}

func assertJSON(t *testing.T, label string, got, want []byte) {
	t.Helper()
	if !equalJSON(got, want) {
		t.Fatalf("%s\ngot:  %s\nwant: %s", label, got, want)
	}
}

func applyConfig(t *testing.T, input map[string]json.RawMessage, fields map[string]any) {
	t.Helper()
	for key, value := range input {
		pointer, ok := fields[key]
		if !ok {
			t.Fatalf("unexpected fixture configuration key %q", key)
		}
		if err := json.Unmarshal(value, pointer); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
	}
}

func layoutOutcome(t *testing.T, c fixtureCase) any {
	l, a := DefaultLayout(), DefaultAssetConfig()
	var printTokens json.RawMessage
	applyConfig(t, c.Config, map[string]any{
		"layout_topnav": &l.Topnav, "layout_fixed_sidebar": &l.FixedSidebar,
		"layout_fixed_navbar": &l.FixedNavbar, "layout_fixed_footer": &l.FixedFooter,
		"layout_compact": &l.Compact, "classes_body": &l.BodyClass, "classes_wrapper": &l.WrapperClass,
		"classes_content_wrapper": &l.ContentClass, "classes_topnav_container": &l.TopnavContainer,
		"sidebar_expand": &l.SidebarExpand, "sidebar_mini": &l.SidebarMini,
		"sidebar_collapse": &l.SidebarCollapse, "sidebar_nav_pills": &l.SidebarPills,
		"sidebar_nav_compact": &l.SidebarNavCompact, "sidebar_nav_indent": &l.SidebarNavIndent,
		"sidebar_without_hover": &l.SidebarWithoutHover, "color_mode.default": &l.ColorMode, "rtl.enabled": &l.RTL,
		"assets.extended_colors": &a.ExtendedColors, "assets.extended_colors_v3_aliases": &a.ExtendedColorsV3Aliases,
		"assets.palette.primary": &a.Palette.Primary, "assets.palette.contrast": new(bool), "print": &printTokens,
	})
	if bytes.Equal(c.Config["assets.palette.contrast"], []byte("false")) {
		a.Palette.Contrast = new(string)
	}
	if printTokens != nil {
		var print string
		if err := json.Unmarshal(printTokens, &print); err == nil {
			l.Print = strings.Fields(print)
		} else if err := json.Unmarshal(printTokens, &l.Print); err != nil {
			t.Fatal(err)
		}
	}
	layout := l.ViewWithAssets(c.Locale, a)
	page := render(t, "adminlte::page", object{"layout": layout})
	root, body := findNode(page, "html", ""), findNode(page, "body", "")
	wrapper := findNode(page, "div", "app-wrapper")
	content := findNode(page, "main", "app-main")
	sidebar := findNode(page, "aside", "app-sidebar")
	navClasses := layout.SidebarNavClasses
	if sidebar != nil {
		nav := findNode(sidebar, "ul", "")
		if nav == nil {
			t.Fatal("sidebar mode missing navigation <ul> inside <aside class=\"app-sidebar\">")
		}
		navClasses = attr(nav, "class")
	}
	var htmlAttrs []string
	for _, a := range root.Attr {
		if slices.Contains([]string{"dir", "data-bs-theme", "data-lte-primary", "data-lte-contrast", "data-lte-print"}, a.Key) {
			htmlAttrs = append(htmlAttrs, fmt.Sprintf("%s=%q", a.Key, a.Val))
		}
	}
	return object{
		"body_classes": attr(body, "class"), "wrapper_classes": attr(wrapper, "class"),
		"content_classes": attr(content, "class"), "html_attributes": strings.Join(htmlAttrs, " "),
		"sidebar_nav_classes": navClasses, "has_sidebar": findNode(page, "aside", "app-sidebar") != nil,
		"has_footer": findNode(page, "footer", "app-footer") != nil,
	}
}

func menuOutcome(t *testing.T, c fixtureCase) any {
	builder, err := ParseMenu(c.Items)
	if err != nil {
		t.Fatal(err)
	}
	// The PHP Builder returns its original config fields verbatim alongside
	// compiled fields. Recover those fields from the input, keyed by identity.
	sources := map[string]object{}
	var remember func([]object)
	remember = func(items []object) {
		for _, raw := range items {
			sources[identity(raw["key"], raw["text"])] = raw
			if submenu, ok := raw["submenu"].([]any); ok {
				children := make([]object, 0, len(submenu))
				for _, child := range submenu {
					children = append(children, child.(object))
				}
				remember(children)
			}
		}
	}
	var original []object
	if err := decodeMenuValue(c.Items, &original); err != nil {
		t.Fatal(err)
	}
	remember(original)
	for _, op := range c.Operations {
		var action string
		var key any
		if err := json.Unmarshal(op[0], &action); err != nil {
			t.Fatal(err)
		}
		if err := decodeMenuValue(op[1], &key); err != nil {
			t.Fatal(err)
		}
		if n, ok := key.(json.Number); ok {
			key, err = n.Int64()
			if err != nil {
				t.Fatal(err)
			}
		}
		var additions []MenuItem
		if len(op) > 2 {
			var originalItem object
			if err := decodeMenuValue(op[2], &originalItem); err != nil {
				t.Fatal(err)
			}
			remember([]object{originalItem})
			item, err := ParseMenu(append(append([]byte{'['}, op[2]...), ']'))
			if err != nil {
				t.Fatal(err)
			}
			additions = item
		}
		if builder.Edit(key, map[string]MenuEdit{"addBefore": Before, "addAfter": After, "addIn": Inside, "remove": Remove}[action], additions...) !=
			(action != "remove" && key != "absent" || action == "remove" && key == "duplicate") {
			t.Fatalf("unexpected edit result for %q %v", action, key)
		}
	}
	const origin = "https://dashboard.test"
	menu := builder.Compile(c.URL, c.Topnav, Bindings{
		URL: func(raw string) string {
			if strings.Contains(raw, "://") || strings.HasPrefix(raw, "#") {
				return raw
			}
			return origin + "/" + strings.TrimPrefix(raw, "/")
		},
		Route: func(route Route) string {
			if params, ok := route.Arguments.(map[string]any); route.Name == "report" && ok {
				if period, ok := params["period"].(string); ok {
					return origin + "/reports/" + url.PathEscape(period)
				}
			}
			return ""
		},
		Authorize: func(ability string, model any) (bool, error) {
			allowed, ok := c.Allows[ability]
			return ok && reflect.DeepEqual(allowed, model), nil
		},
	})
	var project func([]Entry) []object
	project = func(items []Entry) []object {
		result := make([]object, 0, len(items))
		for _, item := range items {
			source, ok := sources[identity(item.Key, item.Text)]
			if !ok {
				t.Fatalf("compiled unknown item %q", item.Text)
			}
			row := maps.Clone(source)
			row["active"], row["href"], row["class"] = item.Active, item.Href.String(), item.Class
			if item.Children != nil {
				row["submenu"], row["submenu_class"] = project(item.Children), item.SubmenuClass
			}
			if item.Data != nil {
				row["data-compiled"] = strings.TrimSpace(renderData(item.Data).String())
			}
			result = append(result, row)
		}
		return result
	}
	sections := map[string][]any{}
	for _, section := range []string{"sidebar", "navbar-left", "navbar-right", "navbar-user"} {
		keys := []any{}
		for _, item := range menu.Section(section) {
			keys = append(keys, item.Key)
		}
		sections[section] = keys
	}
	return object{"items": project(menu.Items()), "sections": sections}
}

func identity(key any, text any) string {
	raw, _ := json.Marshal(key)
	return string(raw) + ":" + fmt.Sprint(text)
}

func assetOutcome(t *testing.T, c fixtureCase) any {
	host := AssetHost{
		Published: func(string) bool { return c.LocalAvailable },
		URL:       func(path string) string { return "https://dashboard.test/" + path },
	}
	config := DefaultAssetConfig()
	const distribution = "4.10.4"
	if c.Fn == "assets" {
		var local, cdn *string
		applyConfig(t, c.Config, map[string]any{
			"mode": &config.Mode, "cdn_fallback": &config.CDNFallback, "cdn.adminlte_css": &cdn, "local.adminlte_css": &local,
		})
		if _, ok := c.Config["cdn.adminlte_css"]; ok {
			config.CDN = map[string]*string{"adminlte_css": cdn}
		}
		if _, ok := c.Config["local.adminlte_css"]; ok {
			config.Local = map[string]*string{"adminlte_css": local}
		}
		var css any
		if resolved := config.Resolve("adminlte_css", c.RTL, distribution, host); resolved.raw != "" {
			css = resolved.String()
		}
		return object{"version": config.Version(distribution), "css": css}
	}
	plugins := Plugins{
		{Key: "first", Name: "aliased", Active: c.Active, Files: []PluginFile{
			{Type: "js", Local: true, Location: "plugins/local.js", Defer: true},
			{Type: "css", Location: "//assets.test/base-{version}.css", RTL: "//assets.test/rtl-{version}.css"},
			{Type: "js", Location: "https://assets.test/second.js"},
			{Type: "unsupported", Location: "https://assets.test/unsupported"},
			{Type: "css"},
		}},
		{Key: "last", Active: true, Files: []PluginFile{{Type: "css", Location: "https://assets.test/last.css"}}},
	}
	page := map[string]PluginActivation{}
	for key, section := range c.Sections {
		if present(section) {
			page[key] = Enable
		} else {
			page[key] = Disable
		}
	}
	assets := plugins.Resolve(page, c.RTL, config.Version(distribution), host)
	engine := goblade.NewEnvironment(Option())
	out, err := engine.Render("adminlte::master", object{"plugin_assets": assets})
	if err != nil {
		t.Fatal(err)
	}
	css, js := []string{}, []string{}
	z := html.NewTokenizer(strings.NewReader(out))
	for kind := z.Next(); kind != html.ErrorToken; kind = z.Next() {
		if kind != html.StartTagToken {
			continue
		}
		raw := string(z.Raw())
		name, _ := z.TagName()
		raw = strings.TrimRight(strings.TrimSuffix(raw, ">"), " \t\r\n") + ">"
		switch string(name) {
		case "link":
			css = append(css, raw)
		case "script":
			js = append(js, raw)
		}
	}
	return object{"css": css, "js": js}
}

func authOutcome(t *testing.T, c fixtureCase) any {
	actions := map[string]string{
		"login": "/login", "register": "/register", "passwords.email": "/password/email",
		"passwords.reset": "/password/reset", "passwords.confirm": "/password/confirm", "verify": "/email/resend",
	}
	f, err := (AuthConfig{Kind: AuthKind(c.Mode), Action: actions[c.Mode], CSRF: "fixture-token", ResetToken: "fixture-reset"}).Form()
	if err != nil {
		t.Fatal(err)
	}
	page := render(t, "adminlte::auth."+c.Mode, object{"adminlte_auth_form": f})
	form := findNode(page, "form", "")
	var inputs []object
	for node := range form.Descendants() {
		if node.Type == html.ElementNode && node.Data == "input" {
			inputs = append(inputs, object{"name": attr(node, "name"), "type": attr(node, "type")})
		}
	}
	return object{"body": attr(findNode(page, "body", ""), "class"),
		"form": object{"action": attr(form, "action"), "method": attr(form, "method"), "inputs": inputs}}
}

func render(t *testing.T, view string, data object) *html.Node {
	t.Helper()
	engine := goblade.NewEnvironment(Option())
	out, err := engine.Render(view, data)
	if err != nil {
		t.Fatal(err)
	}
	doc, err := html.Parse(strings.NewReader(out))
	if err != nil {
		t.Fatal(err)
	}
	return doc
}

func findNode(root *html.Node, tag, class string) *html.Node {
	for n := range root.Descendants() {
		if n.Type == html.ElementNode && n.Data == tag &&
			(class == "" || slices.Contains(strings.Fields(attr(n, "class")), class)) {
			return n
		}
	}
	return nil
}

func attr(node *html.Node, key string) string {
	if node != nil {
		for _, a := range node.Attr {
			if a.Key == key {
				return a.Val
			}
		}
	}
	return ""
}
