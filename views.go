package adminlte

import (
	"cmp"
	"embed"
	"html"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"github.com/bowerbird-si/goblade"
)

//go:embed resources/views
var views embed.FS

// Serve the embedded script as JavaScript at an app-owned URL.
//
//go:embed resources/assets/theme-init.js
var themeInitJS string

// ThemeInitJS returns the static external initializer used by the master view.
func ThemeInitJS() string { return themeInitJS }

// IconRenderer returns trusted application-owned SVG for a named menu icon.
// For example, look up "bi-house" in the application's registered icon set.
type IconRenderer func(name string) (string, error)

// Views returns PHP's embedded Blade view loader. Register it under "adminlte".
func Views() goblade.Loader {
	root, _ := fs.Sub(views, "resources/views")
	return goblade.FSLoader(root)
}

// Option registers the PHP views and helpers for standalone GoBlade. Pass app
// loaders first to support Blade overrides under vendor/adminlte.
func Option(app ...goblade.Loader) goblade.Option {
	return compose(append(Helpers(), goblade.WithLoader(
		goblade.ChainLoader(slices.Clone(app), map[string]goblade.Loader{"adminlte": Views()})))...)
}

func compose[P any, O ~func(P)](options ...O) O {
	return func(settings P) {
		for _, option := range options {
			option(settings)
		}
	}
}

// Helpers returns the GoBlade options for AdminLTE's template functions.
// For example, adminlte_url(value) validates a direct menu or logo URL.
func Helpers() []goblade.Option {
	return []goblade.Option{
		goblade.WithShare("layout", DefaultLayout().View("en")),
		goblade.WithShare("adminlte_url", safeViewURL),
		goblade.WithShare("adminlte_asset_url", func(v any) string { return assetURL(viewString(v)).raw }),
		goblade.WithShare("adminlte_data", renderData),
		goblade.WithShare("adminlte_icon", renderIcon),
		goblade.WithShare("adminlte_auth", authView),
		goblade.WithShare("adminlte_body_class", bodyClass),
		goblade.WithShare("adminlte_search_action", func(v any) string {
			if raw := viewString(v); rootedAction(raw) {
				return raw
			}
			return ""
		}),
		goblade.WithShare("adminlte_metadata", renderMetadata),
		goblade.WithShare("adminlte_manifest_url", manifestURL),
		goblade.WithShare("adminlte_badge", badgeColor),
	}
}

func viewString(v any) string {
	switch v := v.(type) {
	case string:
		return v
	case SafeURL:
		return v.raw
	default:
		return ""
	}
}

func safeViewURL(v any) string {
	u, _ := ParseURL(viewString(v))
	return u.raw
}

func renderData(value any) goblade.HTML {
	attrs, _ := value.(map[string]string)
	var b strings.Builder
	seen := map[string]bool{}
	for _, key := range slices.Sorted(maps.Keys(attrs)) {
		name := strings.ToLower(key)
		if !validDataKey(key) || seen[name] {
			continue
		}
		seen[name] = true
		b.WriteString(" data-")
		b.WriteString(name)
		b.WriteString(`="`)
		b.WriteString(html.EscapeString(attrs[key]))
		b.WriteByte('"')
	}
	return goblade.TrustedHTML(b.String())
}

func renderIcon(value any) (goblade.HTML, error) {
	entry, ok := value.(Entry)
	if !ok {
		return goblade.HTML{}, nil
	}
	svg, err := entry.IconHTML()
	return goblade.TrustedHTML(svg), err
}

func manifestURL(raw, integrity, crossOrigin any) string {
	if !validMetadata(viewString(integrity), viewString(crossOrigin)) {
		return ""
	}
	return assetURL(viewString(raw)).raw
}

func renderMetadata(integrity, crossOrigin any) goblade.HTML {
	digest, cross := viewString(integrity), viewString(crossOrigin)
	if !validMetadata(digest, cross) {
		return goblade.HTML{}
	}
	var b strings.Builder
	if digest != "" {
		b.WriteString(` integrity="` + html.EscapeString(digest) + `"`)
	}
	if cross != "" {
		b.WriteString(` crossorigin="` + html.EscapeString(cross) + `"`)
	}
	return goblade.TrustedHTML(b.String())
}

// Title corresponds to PHP's title, title_prefix and title_postfix settings.
type Title struct {
	// Text is the default document title shown when no title section is provided.
	Text string
	// Prefix appears before the title.
	Prefix string
	// Postfix appears after the title.
	Postfix string
}

// Logo corresponds to PHP's logo text and image settings.
type Logo struct {
	// Text is the plain-text brand name.
	Text string
	// URL is the optional validated image URL.
	URL string
	// Alt is the image's alternative text.
	Alt string
}

// Theme configures PHP's color-mode initializer.
type Theme struct {
	// InitURL is the app-owned URL serving ThemeInitJS.
	InitURL string
}

// Navbar configures navigation labels in the PHP page shell.
type Navbar struct {
	// Label is the navigation region's accessible name.
	Label string
	// ToggleSidebar is the sidebar toggle's accessible name.
	ToggleSidebar string
}

// Sidebar configures sidebar labels in the PHP page shell.
type Sidebar struct {
	// Label is the sidebar navigation's accessible name.
	Label string
}

// Footer provides optional plain text for the PHP page footer.
type Footer struct {
	// Text is used when the application supplies no footer section.
	Text string
}

// Preloader configures the optional page loading status.
type Preloader struct {
	// Text is shown until window load when the initializer is enabled.
	Text string
}

// PageConfig combines the PHP shell settings used by the embedded views.
type PageConfig struct {
	// Title controls the default title.
	Title Title
	// Logo controls branding.
	Logo Logo
	// Theme controls the external initializer.
	Theme Theme
	// Navbar controls navigation labels.
	Navbar Navbar
	// Sidebar controls its navigation label.
	Sidebar Sidebar
	// Footer controls the default footer text.
	Footer Footer
	// Preloader controls the optional loading status.
	Preloader Preloader
	// CSRF adds the application's token to the shell's CSRF meta tag.
	CSRF string
}

// View builds the shell bindings. For example, use PageConfig{}.View(layout.View("en"), menu).
func (c PageConfig) View(layout LayoutView, menu Menu) map[string]any {
	return map[string]any{
		"layout": layout, "menu": menu.View(), "brand": cmp.Or(c.Logo.Text, "AdminLTE"),
		"title_default": cmp.Or(c.Title.Text, "AdminLTE 4"), "title_prefix": c.Title.Prefix, "title_postfix": c.Title.Postfix,
		"logo_url": c.Logo.URL, "logo_alt": c.Logo.Alt, "theme_init_url": c.Theme.InitURL, "adminlte_csrf_token": c.CSRF,
		"navbar_label": cmp.Or(c.Navbar.Label, "Main navigation"), "sidebar_label": cmp.Or(c.Sidebar.Label, "Sidebar"),
		"toggle_sidebar": cmp.Or(c.Navbar.ToggleSidebar, "Toggle sidebar"),
		"footer_text":    c.Footer.Text, "preloader_text": c.Preloader.Text,
	}
}
