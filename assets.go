package adminlte

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"net/url"
	"strings"
)

// Preset references from jeroennoten/laravel-adminlte v4.1.0 (MIT).
//
//go:embed resources/config/presets.json
var assetPresets []byte

// AssetHost supplies PHP's public path lookup and URL generator. The zero
// value treats files as unpublished and returns root-relative URLs.
type AssetHost struct {
	// Published checks if a validated relative path exists in the public directory.
	Published func(path string) bool
	// URL converts a validated relative path into a public URL.
	URL func(path string) string
}

func (h AssetHost) url(path string) string {
	if h.URL != nil {
		return h.URL(path)
	}
	return "/" + path
}

// Palette contains PHP's assets.palette settings.
type Palette struct {
	// Primary names a palette available in the selected extended colors stylesheet.
	Primary string
	// Contrast sets "aa" explicitly or sets "" to disable the legacy default.
	Contrast *string
}

// AssetConfig overrides PHP's core asset locations and dependencies.
// Start with DefaultAssetConfig() to enable the default dependencies and fallback.
type AssetConfig struct {
	// Mode selects local-first ("local") or CDN-first ("cdn") resolution.
	Mode string
	// CDNFallback permits a CDN URL when a local file is unpublished.
	CDNFallback bool
	// AdminLTEVersion overrides the version inserted into CDN references.
	AdminLTEVersion string
	// ExtendedColors loads the optional extended colors stylesheet.
	ExtendedColors bool
	// ExtendedColorsV3Aliases selects the legacy color names.
	ExtendedColorsV3Aliases bool
	// Palette configures HTML palette attributes.
	Palette Palette
	// BootstrapJS enables the Bootstrap bundle.
	BootstrapJS bool
	// BootstrapIcons enables the Bootstrap Icons stylesheet.
	BootstrapIcons bool
	// Fonts enables the Source Sans stylesheet.
	Fonts bool
	// OverlayScrollbars enables the OverlayScrollbars stylesheet and script.
	OverlayScrollbars bool
	// Local overrides individual public paths. A nil entry disables that location.
	Local map[string]*string
	// CDN overrides individual CDN URLs. A nil entry disables that location.
	CDN map[string]*string
}

type presets struct {
	Assets  struct{ Local, CDN map[string]*string }
	Plugins json.RawMessage
}

var shipped = loadPresets()

func loadPresets() presets {
	var p presets
	if err := json.Unmarshal(assetPresets, &p); err != nil {
		panic(err)
	}
	return p
}

// DefaultAssetConfig returns the PHP core asset defaults with local-first resolution.
func DefaultAssetConfig() AssetConfig {
	return AssetConfig{Mode: "local", CDNFallback: true, BootstrapJS: true,
		BootstrapIcons: true, Fonts: true, OverlayScrollbars: true}
}

func (c AssetConfig) palette() (primary, contrast string) {
	colors := "amber fuchsia graphite indigo midnight navy olive orange pink sky slate steel teal violet"
	if c.ExtendedColorsV3Aliases {
		colors = "blue cyan fuchsia gray gray-dark green indigo lightblue lime maroon navy olive orange pink purple red teal yellow"
	}
	if c.ExtendedColors && c.Palette.Primary != "" &&
		strings.Contains(" secondary success danger warning info light dark "+colors+" ", " "+c.Palette.Primary+" ") &&
		!strings.Contains(c.Palette.Primary, " ") {
		primary = c.Palette.Primary
	}
	if (c.Palette.Contrast == nil && c.ExtendedColors && c.ExtendedColorsV3Aliases) ||
		(c.Palette.Contrast != nil && *c.Palette.Contrast == "aa") {
		contrast = "aa"
	}
	return primary, contrast
}

// Version returns the PHP asset version placeholder. By default, "v4.10.4" becomes "4.10".
func (c AssetConfig) Version(distribution string) string {
	if c.AdminLTEVersion != "" {
		return c.AdminLTEVersion
	}
	distribution = strings.TrimLeft(distribution, "v")
	major, tail, ok := strings.Cut(distribution, ".")
	minor := len(tail) - len(strings.TrimLeft(tail, "0123456789"))
	if !ok || major == "" || strings.Trim(major, "0123456789") != "" || minor == 0 {
		return "4.8"
	}
	return major + "." + tail[:minor]
}

// Resolve resolves a PHP core asset key, such as "adminlte_css", or returns a zero URL.
func (c AssetConfig) Resolve(key string, rtl bool, distribution string, host AssetHost) SafeURL {
	if rtl {
		switch key {
		case "adminlte_css":
			key = "adminlte_rtl_css"
		case "colors_css":
			key = "colors_rtl_css"
		case "colors_v3_css":
			key = "colors_v3_rtl_css"
		}
	}
	cdn := assetURL(strings.ReplaceAll(location(c.CDN, shipped.Assets.CDN, key), "{version}", c.Version(distribution)))
	local := location(c.Local, shipped.Assets.Local, key)
	if !localPath(local) {
		return cdn
	}
	if c.Mode == "cdn" {
		if cdn.raw != "" {
			return cdn
		}
	} else if c.CDNFallback && cdn.raw != "" && (host.Published == nil || !host.Published(local)) {
		return cdn
	}
	return assetURL(host.url(local))
}

func location(configured, defaults map[string]*string, key string) string {
	value, exists := configured[key]
	if !exists {
		value = defaults[key]
	}
	if value != nil {
		return *value
	}
	return ""
}

func localPath(raw string) bool {
	path, err := url.PathUnescape(raw)
	if err != nil || strings.ContainsAny(path, "\\:?#%") || strings.ContainsRune(path, 0) {
		return false
	}
	for segment := range strings.SplitSeq(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

// Page resolves the ordered core dependencies used by PHP's master view.
func (c AssetConfig) Page(rtl bool, distribution string, host AssetHost) PageAssets {
	colors := "colors_css"
	if c.ExtendedColorsV3Aliases {
		colors = "colors_v3_css"
	}
	var page PageAssets
	for _, item := range []struct {
		key, kind string
		enabled   bool
	}{
		{"fonts_css", "css", c.Fonts},
		{"overlayscrollbars_css", "css", c.OverlayScrollbars},
		{"bootstrap_icons_css", "css", c.BootstrapIcons},
		{"adminlte_css", "css", true},
		{colors, "css", c.ExtendedColors},
		{"overlayscrollbars_js", "js", c.OverlayScrollbars},
		{"bootstrap_js", "js", c.BootstrapJS},
		{"adminlte_js", "js", true},
	} {
		if item.enabled {
			page.add(item.kind, Asset{URL: c.Resolve(item.key, rtl, distribution, host)})
		}
	}
	return page
}

// PluginActivation overrides the PHP plugin default for one page.
type PluginActivation uint8

const (
	// Inherit uses the configured default.
	Inherit PluginActivation = iota
	// Enable includes the plugin for this page.
	Enable
	// Disable omits the plugin for this page.
	Disable
)

// Plugin is one entry in PHP's plugins configuration.
type Plugin struct {
	// Key is the configuration identifier used when Name is empty.
	Key string `json:"-"`
	// Name optionally overrides the activation key.
	Name string `json:"name"`
	// Active enables the plugin by default.
	Active bool `json:"active"`
	// Files is the declaration order of the stylesheet and script references.
	Files []PluginFile `json:"files"`
}

// PluginFile configures one PHP plugin file.
type PluginFile struct {
	// Type is "css" or "js".
	Type string `json:"type"`
	// Local resolves Location or RTL through the host's public URL callback.
	Local bool `json:"asset"`
	// Location is a URL or public path, optionally containing {version}.
	Location string `json:"location"`
	// RTL replaces Location for right-to-left pages when nonempty.
	RTL string `json:"rtl"`
	// Defer adds defer to script tags.
	Defer bool `json:"defer"`
	// Integrity is optional sha256, sha384 or sha512 subresource integrity metadata.
	Integrity string `json:"integrity"`
	// CrossOrigin is "", "anonymous" or "use-credentials".
	CrossOrigin string `json:"crossorigin"`
}

// Plugins holds PHP plugin declarations in render order.
type Plugins []Plugin

// PluginPresets returns a fresh copy of the named PHP plugin presets.
func PluginPresets() Plugins {
	dec := json.NewDecoder(bytes.NewReader(shipped.Plugins))
	if _, err := dec.Token(); err != nil {
		panic(err)
	}
	var plugins Plugins
	for dec.More() {
		key, err := dec.Token()
		if err != nil {
			panic(err)
		}
		p := Plugin{Key: key.(string)}
		if err := dec.Decode(&p); err != nil {
			panic(err)
		}
		plugins = append(plugins, p)
	}
	return plugins
}

// Resolve builds CSS and JS passes in declaration order. It drops unsupported
// file types, invalid URLs and invalid integrity or crossorigin metadata.
func (ps Plugins) Resolve(page map[string]PluginActivation, rtl bool, version string, host AssetHost) PageAssets {
	var result PageAssets
	for _, p := range ps {
		name := p.Name
		if name == "" {
			name = p.Key
		}
		if override := page[name]; override != Enable && (override == Disable || !p.Active) {
			continue
		}
		for _, file := range p.Files {
			raw := file.Location
			if rtl && present(file.RTL) {
				raw = file.RTL
			}
			raw = strings.ReplaceAll(raw, "{version}", version)
			if file.Local {
				if !localPath(raw) {
					continue
				}
				raw = host.url(raw)
			}
			result.add(file.Type, Asset{URL: assetURL(raw), Defer: file.Defer,
				Integrity: file.Integrity, CrossOrigin: file.CrossOrigin})
		}
	}
	return result
}

// Asset is a validated stylesheet or script used by the PHP master view.
type Asset struct {
	// URL is the resource location.
	URL SafeURL
	// Defer adds the defer attribute to script tags.
	Defer bool
	// Integrity stores the optional integrity digest list.
	Integrity string
	// CrossOrigin controls the browser request's CORS credentials mode.
	CrossOrigin string
}

// PageAssets contains two ordered passes for PHP's master and plugins views.
type PageAssets struct {
	// CSS contains the stylesheets.
	CSS []Asset
	// JS contains the scripts.
	JS []Asset
}

func (p *PageAssets) add(kind string, a Asset) {
	if a.URL.raw == "" || !validMetadata(a.Integrity, a.CrossOrigin) {
		return
	}
	if a.Integrity != "" && a.CrossOrigin == "" && !strings.HasPrefix(a.URL.raw, "/") {
		a.CrossOrigin = "anonymous"
	}
	switch kind {
	case "css":
		p.CSS = append(p.CSS, a)
	case "js":
		p.JS = append(p.JS, a)
	}
}

func validMetadata(integrity, crossorigin string) bool {
	switch crossorigin {
	case "", "anonymous", "use-credentials":
	default:
		return false
	}
	if integrity == "" {
		return true
	}
	if len(integrity) > 1024 || strings.ContainsAny(integrity, "\t\r\n") {
		return false
	}
	tokens := strings.Fields(integrity)
	for _, token := range tokens {
		algorithm, encoded, _ := strings.Cut(token, "-")
		wanted := map[string]int{"sha256": 32, "sha384": 48, "sha512": 64}[algorithm]
		decoded, err := base64.StdEncoding.Strict().DecodeString(encoded)
		if err != nil {
			decoded, err = base64.RawStdEncoding.Strict().DecodeString(encoded)
		}
		if wanted == 0 || err != nil || len(decoded) != wanted {
			return false
		}
	}
	return len(tokens) != 0
}
