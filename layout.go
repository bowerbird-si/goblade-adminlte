package adminlte

import (
	"slices"
	"strings"
)

// ColorMode selects PHP's color_mode.default, for example Dark.
type ColorMode string

const (
	// Auto follows the browser's color preference when the theme script is loaded.
	Auto ColorMode = "auto"
	// Light starts with the Bootstrap light theme.
	Light ColorMode = "light"
	// Dark starts with the Bootstrap dark theme.
	Dark ColorMode = "dark"
)

// Layout holds the PHP LayoutHelper settings. Start with DefaultLayout().
type Layout struct {
	// Topnav uses the top-navigation shell.
	Topnav bool
	// FixedSidebar enables layout-fixed in sidebar mode.
	FixedSidebar bool
	// FixedNavbar enables fixed-header.
	FixedNavbar bool
	// FixedFooter enables fixed-footer and always renders a footer.
	FixedFooter bool
	// Compact enables compact-mode.
	Compact bool
	// SidebarMini enables sidebar-mini.
	SidebarMini bool
	// SidebarCollapse starts the sidebar collapsed.
	SidebarCollapse bool
	// SidebarNavCompact enables nav-compact.
	SidebarNavCompact bool
	// SidebarNavIndent enables nav-indent.
	SidebarNavIndent bool
	// SidebarWithoutHover disables hover expansion.
	SidebarWithoutHover bool
	// SidebarExpand selects sm, md, lg, xl or xxl. The fallback is lg.
	SidebarExpand string
	// SidebarPills adds nav-pills.
	SidebarPills bool
	// BodyClass adds an escaped class to the body.
	BodyClass string
	// WrapperClass adds an escaped class to app-wrapper.
	WrapperClass string
	// ContentClass adds an escaped class to app-main.
	ContentClass string
	// TopnavContainer replaces container-fluid in top-navigation mode.
	TopnavContainer string
	// ColorMode sets the authored Bootstrap theme.
	ColorMode ColorMode
	// RTL overrides locale-based direction when non-nil.
	RTL *bool
	// Print selects the AdminLTE plain and app print modes.
	Print []string
}

// DefaultLayout gives the PHP defaults, including fixed and mini sidebar modes.
func DefaultLayout() Layout {
	return Layout{FixedSidebar: true, SidebarMini: true, SidebarExpand: "lg",
		BodyClass: "bg-body-tertiary", TopnavContainer: "container-fluid", ColorMode: Auto}
}

// LayoutView is resolved Blade data from PHP's layout and asset settings.
type LayoutView struct {
	// Locale is the HTML language tag, with underscores converted to hyphens.
	Locale string
	// RTL indicates a right-to-left layout.
	RTL bool
	// BodyClasses contains the ordered body classes.
	BodyClasses string
	// WrapperClasses contains the app-wrapper classes.
	WrapperClasses string
	// ContentClasses contains the app-main classes.
	ContentClasses string
	// Topnav selects the shell without a sidebar.
	Topnav bool
	// Container is the content and navbar container class.
	Container string
	// FixedFooter indicates that the shell always renders a footer.
	FixedFooter bool
	// Theme is the authored light or dark mode.
	Theme ColorMode
	// PalettePrimary contains the allowlisted primary palette name.
	PalettePrimary string
	// PaletteContrast is the optional aa contrast mode.
	PaletteContrast string
	// Print contains the ordered and allowlisted print modes.
	Print string
	// SidebarBreakpoint is a nondefault sidebar width in CSS pixels (for example "767.98"),
	// matching PHP Laravel-AdminLTE v4.1.0's data-sidebar-breakpoint attribute.
	SidebarBreakpoint string
	// SidebarNavClasses contains the sidebar navigation classes.
	SidebarNavClasses string
}

// View resolves PHP's layout classes and direction for a locale such as "ar_SA".
func (l Layout) View(locale string) LayoutView {
	return l.ViewWithAssets(locale, AssetConfig{})
}

// ViewWithAssets resolves the layout and the selected PHP asset palette.
func (l Layout) ViewWithAssets(locale string, assets AssetConfig) LayoutView {
	locale = strings.ReplaceAll(locale, "_", "-")
	language, _, _ := strings.Cut(strings.ToLower(locale), "-")
	rtl := strings.EqualFold(locale, "uz-AF") ||
		slices.Contains(strings.Fields("ar arc ckb dv fa ha he khw ks ps sd ug ur yi"), language)
	if l.RTL != nil {
		rtl = *l.RTL
	}
	expand := strings.ToLower(strings.TrimSpace(l.SidebarExpand))
	width, ok := map[string]string{
		"sm":  "575.98",
		"md":  "767.98",
		"lg":  "",
		"xl":  "1199.98",
		"xxl": "1399.98",
	}[expand]
	if !ok {
		expand = "lg"
		width = ""
	}
	var classes []string
	add := func(enabled bool, class string) {
		if enabled {
			classes = append(classes, class)
		}
	}
	add(l.FixedSidebar && !l.Topnav, "layout-fixed")
	add(l.FixedNavbar, "fixed-header")
	add(l.FixedFooter, "fixed-footer")
	add(l.Compact, "compact-mode")
	if !l.Topnav {
		classes = append(classes, "sidebar-expand-"+expand)
		add(l.SidebarMini, "sidebar-mini")
		add(l.SidebarCollapse, "sidebar-collapse")
		add(l.SidebarNavCompact, "nav-compact")
		add(l.SidebarNavIndent, "nav-indent")
		add(l.SidebarWithoutHover, "sidebar-without-hover")
	}
	add(present(l.BodyClass) && !slices.Contains(classes, l.BodyClass), l.BodyClass)
	container := "container-fluid"
	if l.Topnav && present(l.TopnavContainer) {
		container = l.TopnavContainer
	}
	var print []string
	for _, token := range []string{"plain", "app"} {
		if slices.Contains(l.Print, token) {
			print = append(print, token)
		}
	}
	var theme ColorMode
	if l.ColorMode == Light || l.ColorMode == Dark {
		theme = l.ColorMode
	}
	primary, contrast := assets.palette()
	nav := "nav sidebar-menu flex-column"
	if l.SidebarPills {
		nav += " nav-pills"
	}
	return LayoutView{
		Locale: locale, RTL: rtl, BodyClasses: strings.Join(classes, " "),
		WrapperClasses: joinClass("app-wrapper", l.WrapperClass), ContentClasses: joinClass("app-main", l.ContentClass),
		Topnav: l.Topnav, Container: container, FixedFooter: l.FixedFooter, Theme: theme,
		PalettePrimary: primary, PaletteContrast: contrast, Print: strings.Join(print, " "),
		SidebarBreakpoint: width, SidebarNavClasses: nav,
	}
}

func present(s string) bool { return s != "" && s != "0" }

func joinClass(base, extra string) string {
	if !present(extra) {
		return base
	}
	if base == "" {
		return extra
	}
	return base + " " + extra
}
