package adminlte

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade"
)

func TestDashboardSlotsAndOverrides(t *testing.T) {
	loader := goblade.FSLoader(fstest.MapFS{
		"dashboard.blade.html": {Data: []byte(`@extends('adminlte::page')
@section('title', 'Report <Q1>')
@section('navbar_left')<li>left slot</li>@endsection
@section('navbar_right')<li>right slot</li>@endsection
@section('navbar_user')<li>user slot</li>@endsection
@section('content_header')<h1>Overview</h1>@endsection
@section('content_top')<div>above</div>@endsection
@section('content')<x-adminlte::card title="Monthly"><p>Body</p></x-adminlte::card>@endsection
@section('content_bottom')<div>below</div>@endsection
@section('footer')<span>Footer slot</span>@endsection
@push('css')<link rel="stylesheet" href="/dashboard.css">@endpush
@push('js')<script src="/dashboard.js"></script>@endpush`)},
		"vendor/adminlte/partials/brand.blade.html": {Data: []byte(`<span data-override="brand">{{ brand }}</span>`)},
	})
	engine := goblade.NewEnvironment(Option(loader))
	layout := DefaultLayout()
	layout.Topnav, layout.TopnavContainer = true, "container-xl"
	menu := MenuBuilder{{Text: "Reports", URL: "/reports", Submenu: []MenuItem{{
		Text: "History", Submenu: []MenuItem{{Text: "Last year", URL: "/reports/last-year"}},
	}}}}
	config := PageConfig{Title: Title{Prefix: "Site | "}, Logo: Logo{Text: "Brand <&>"}}
	out, err := engine.Render("dashboard", config.View(layout.View("en"), menu.Compile("/reports/last-year", true, Bindings{})))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{
		"<title>Site | Report &lt;Q1&gt;</title>", `data-override="brand">Brand &lt;&amp;&gt;</span>`,
		`href="#main-content"`, `href="#navigation"`, `id="navigation"`, `id="main-content"`, "container-xl",
		"left slot", "right slot", "user slot", "<details>", `aria-current="page"`,
		"<h1>Overview</h1>", "<div>above</div>", `<h2 class="card-title">Monthly</h2>`,
		"<p>Body</p>", "<div>below</div>", "<span>Footer slot</span>", "/dashboard.css", "/dashboard.js",
	} {
		if !strings.Contains(out, needle) {
			t.Errorf("missing %q in %s", needle, out)
		}
	}
	if strings.Contains(out, "app-sidebar") || strings.Contains(out, `data-lte-toggle="sidebar"`) {
		t.Fatal("sidebar rendered in topnav mode")
	}
}

func TestSidebarBreakpoints(t *testing.T) {
	for _, tc := range []struct {
		input     string
		wantClass string
		wantWidth string
	}{
		{"sm", "sidebar-expand-sm", "575.98"},
		{"md", "sidebar-expand-md", "767.98"},
		{" MD ", "sidebar-expand-md", "767.98"},
		{"lg", "sidebar-expand-lg", ""},
		{"xl", "sidebar-expand-xl", "1199.98"},
		{"xxl", "sidebar-expand-xxl", "1399.98"},
		{"unknown", "sidebar-expand-lg", ""},
	} {
		l := DefaultLayout()
		l.SidebarExpand = tc.input
		l.SidebarPills = true
		page := render(t, "adminlte::page", object{"layout": l.View("en")})
		if bodyClass := attr(findNode(page, "body", ""), "class"); !strings.Contains(bodyClass, tc.wantClass) {
			t.Fatalf("%q body class = %q, want %q", tc.input, bodyClass, tc.wantClass)
		}
		if got := attr(findNode(page, "aside", "app-sidebar"), "data-sidebar-breakpoint"); got != tc.wantWidth {
			t.Fatalf("%q width: got %q want %q", tc.input, got, tc.wantWidth)
		}
	}
}

func TestEmptyBadgeNotTranslated(t *testing.T) {
	menu := MenuBuilder{{Text: "Reports", URL: "/reports"}}
	items := menu.Compile("/", false, Bindings{
		Translate: func(s string) string { return "[" + s + "]" },
	}).Items()
	if len(items) != 1 || items[0].Text != "[Reports]" || items[0].Badge != "" {
		t.Fatalf("items = %+v, want Text=[Reports] Badge=\"\"", items)
	}
}

func TestViewEscaping(t *testing.T) {
	const payload = `"><img src=x onerror=alert(1)>`
	menu := MenuBuilder{
		{Text: payload, URL: "vbscript:bad()", Classes: payload, Badge: payload,
			BadgeColor: payload, Icon: "demo", Data: map[string]any{"valid": payload, `oops" onclick`: payload}},
		{Text: "Unsafe route", Route: Route{Name: "unsafe"}},
	}
	bindings := Bindings{
		Route: func(Route) string { return "javascript:alert(1)" },
		Icon: func(name string) (string, error) {
			if name != "demo" {
				return "", fmt.Errorf("unexpected icon %s", name)
			}
			return `<svg class="nav-icon" aria-hidden="true" focusable="false"></svg>`, nil
		},
	}
	config := PageConfig{
		Title: Title{Text: payload}, Logo: Logo{Text: payload, URL: "data:image/svg+xml,bad", Alt: payload},
		Theme: Theme{InitURL: "/theme.js"}, Footer: Footer{Text: payload}, Preloader: Preloader{Text: payload}, CSRF: payload,
	}
	engine := goblade.NewEnvironment(Option())
	data := config.View(DefaultLayout().View("en"), menu.Compile("/", false, bindings))
	data["stylesheet_url"] = "javascript:style()"
	out, err := engine.Render("adminlte::page", data)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "<img") || strings.Contains(out, "javascript:") || strings.Contains(out, "vbscript:") ||
		strings.Contains(out, "data:image") || strings.Contains(out, " onclick=") {
		t.Fatalf("escaped content broke out: %s", out)
	}
	for _, want := range []string{`data-valid="`, `&lt;img`, `text-bg-secondary`, `<svg class="nav-icon"`,
		`data-adminlte-preloader role="status"`, `<footer class="app-footer">`, `<meta name="csrf-token"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q: %s", want, out)
		}
	}
	config.Logo.URL = "/logo.svg?a=1&b=2"
	page := render(t, "adminlte::page", config.View(DefaultLayout().View("en"), Menu{}))
	image := findNode(page, "img", "brand-image")
	if attr(image, "src") != config.Logo.URL || attr(image, "alt") != payload || attr(image, "onerror") != "" {
		t.Fatal("logo attributes did not round-trip as data")
	}
}

func TestConcurrentDashboard(t *testing.T) {
	engine := goblade.NewEnvironment(Option())
	menu := MenuBuilder{{Text: "Public", URL: "/public"}, {Text: "Private", URL: "/private", Can: []string{"private"}}}
	layout := DefaultLayout().View("en")
	var workers sync.WaitGroup
	for i := range 40 {
		workers.Go(func() {
			allowed := i%2 == 0
			path, marker := "/public", `href="/public" class="nav-link active" aria-current="page"`
			if allowed {
				path, marker = "/private", `href="/private" class="nav-link active" aria-current="page"`
			}
			b := Bindings{Authorize: func(string, any) (bool, error) { return allowed, nil }}
			out, err := engine.Render("adminlte::page", PageConfig{}.View(layout, menu.Compile(path, false, b)))
			if err != nil || allowed != strings.Contains(out, "Private") || !strings.Contains(out, marker) {
				t.Errorf("render for %s: %v, output: %s", path, err, out)
			}
		})
	}
	workers.Wait()
}

func TestLayoutLabels(t *testing.T) {
	config := PageConfig{
		Title:   Title{Text: "Reports", Prefix: "Site | ", Postfix: " | Secure"},
		Navbar:  Navbar{Label: "Primary nav", ToggleSidebar: "Open menu"},
		Sidebar: Sidebar{Label: "Section navigation"},
	}
	page := render(t, "adminlte::page", config.View(DefaultLayout().View("he_IL"), Menu{}))
	title := findNode(page, "title", "")
	nav := findNode(page, "nav", "app-header")
	toggle := findNode(page, "button", "nav-link")
	if title == nil || title.FirstChild == nil || title.FirstChild.Data != "Site | Reports | Secure" ||
		attr(nav, "aria-label") != "Primary nav" || attr(toggle, "aria-label") != "Open menu" ||
		attr(findNode(page, "html", ""), "lang") != "he-IL" {
		t.Fatal("document labels or direction data did not render")
	}
	sidebar := findNode(page, "aside", "app-sidebar")
	if attr(findNode(sidebar, "nav", ""), "aria-label") != "Section navigation" {
		t.Fatal("sidebar label did not render")
	}
}
