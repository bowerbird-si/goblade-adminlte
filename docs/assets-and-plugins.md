# Assets and plugins

Build an ordered asset manifest for a page. Supply a public-path lookup for local mode or use the pinned CDN presets for styles, scripts and plugins.

```go
layoutConfig := adminlte.DefaultLayout()
assets := adminlte.DefaultAssetConfig()
layout := layoutConfig.ViewWithAssets("en", assets)
host := adminlte.AssetHost{}
const distribution = "4.10.4"

data := adminlte.PageConfig{}.View(layout, adminlte.Menu{})
data["core_assets"] = assets.Page(layout.RTL, distribution, host)
data["plugin_assets"] = adminlte.PluginPresets().Resolve(
    map[string]adminlte.PluginActivation{"Select2": adminlte.Enable},
    layout.RTL, assets.Version(distribution), host,
)
```

### Local files and CDN

`DefaultAssetConfig` enables fonts, Bootstrap Icons, OverlayScrollbars and the Bootstrap bundle. Resolution prefers a published local file. With the default `AssetHost{}`, files are considered unpublished and the stock config uses CDN fallback. Supply `AssetHost.Published` to check your public directory and optionally `AssetHost.URL` to map relative paths to public URLs. Disable CDN fallback to return a configured local reference even when it is unpublished. Set `Mode: "cdn"` to prefer CDN values.

The `Local` and `CDN` maps override individual locations such as `adminlte_css`, `adminlte_rtl_css` and `adminlte_js`. An explicit nil map entry disables that location. Use `AdminLTEVersion` to override the substitution in `{version}` URLs. The default derives a release line such as `4.10` from `4.10.4`, with `4.8` as the fallback when the version cannot be parsed. Pass `layout.RTL` to select the correct directional styles. Enable `ExtendedColors` and set `Palette.Primary` to an available palette name. Enable `ExtendedColorsV3Aliases` for legacy names.

### Plugins and integrity

Plugins start disabled in the presets. Override a plugin using `Enable`, `Disable` or `Inherit` by its `Name` when set and its `Key` otherwise. Declare custom plugins in a slice to control render order. Set `PluginFile.Local` for a public path or give it an HTTPS URL. Add `Integrity` with valid SHA-256, SHA-384 or SHA-512 SRI metadata, and set `CrossOrigin` to `anonymous` or `use-credentials` if needed. When a plugin uses SRI with an absolute URL, the resolver defaults its CORS mode to anonymous. Invalid locations or metadata are omitted. The presets contain URLs and omit integrity hashes.

Serve the bytes from `adminlte.ThemeInitJS()` as a JavaScript file. Set `PageConfig.Theme.InitURL` to its URL, for example `/theme.js`. The master layout loads it before stylesheets so it can resolve the authored mode or the browser preference early. The initializer also clears the optional loading status after window load.
