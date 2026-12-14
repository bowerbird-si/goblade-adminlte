# Migrating from PHP

Map Laravel-AdminLTE 4.1 layout settings, Blade views, menus, plugin declarations and authentication forms onto GoBlade and Laravel for Go.

PHP applications typically declare a menu in `config/adminlte.php` and return a Blade view from the controller.

```php
// config/adminlte.php
'menu' => [
    ['text' => 'Reports', 'route' => 'reports.show', 'can' => 'view-reports'],
];

// Controller
return view('reports');
```

In Go, use [the Laravel adapter](laravel.md) to compile the menu from the live request and build the view data:

```go
layout := adminlte.DefaultLayout().View("en")
menu := adminlte.MenuBuilder{{
    Text: "Reports", Route: adminlte.Route{Name: "reports.show"},
    Can: []string{"view-reports"},
}}
compiled := adminltelaravel.CompileMenu(r, menu, layout.Topnav, checkPolicy, adminlte.Bindings{})
return blade.View(r, "reports", adminlte.PageConfig{}.View(layout, compiled)).ToResponse()
```

The `reports` view can still use `@extends('adminlte::page')`.

| PHP | Go |
| --- | --- |
| `AdminLteServiceProvider` | `adminltelaravel.Package` or `adminltelaravel.BladeOption` |
| `LayoutHelper` and `layout_*` | `DefaultLayout`, `Layout.View`, and `Layout.ViewWithAssets` |
| `title`, `title_prefix`, `title_postfix` | `PageConfig.Title` |
| `logo`, `logo_img` | Escaped text and an optional image in `PageConfig.Logo` |
| `BuildingMenu`, `addBefore`, `addAfter`, `addIn`, `remove` | `MenuBuilder.Add` and `MenuBuilder.Edit` |
| `itemKeyExists` | `MenuBuilder.ContainsKey` |
| `AdminLte::menu('sidebar')` | `MenuBuilder.Compile`, then `Menu.Section("sidebar")` |
| PHP menu filters | `Bindings` and optional Go `Filter` callbacks |
| `adminlte.assets` and `adminlte.plugins` | `DefaultAssetConfig`, `AssetConfig.Page`, `PluginPresets` and `Plugins.Resolve` |
| `@section('plugins.Select2', true)` | Pass `map[string]adminlte.PluginActivation{"Select2": adminlte.Enable}` to `Plugins.Resolve` |
| PHP auth views | Call `AuthConfig.Form` and pass the result as `adminlte_auth_form` |
| `resources/views/vendor/adminlte` | `vendor/adminlte` inside the configured Blade filesystem |

## Differences you may need to account for

- **Shell and widgets.** The app passes explicit view data. The shell renders dashboard slots, either navigation layout, a brand, content and a footer. The lightweight loading status uses the external initializer. The first release defers the PHP widget suite, full-screen preloader, right offcanvas, iframe mode and the card's PHP-specific options. Nested navbar groups use in-place disclosures.
- **Color mode.** The external initializer reads the authored mode or the browser preference. Browser storage, server persistence and PHP Livewire runtime settings have no corresponding integration.
- **Navigation.** Configure or edit a declaration in Go instead of subscribing to the PHP menu event. Go filter functions run before the standard filters with authorization checks around them. Translation callbacks return plain text. Go regular expressions cover common active rules and exclude PCRE-specific syntax. A missing or failed gate hides restricted entries.
- **Links, data and icons.** Validate links with `ParseURL`. Invalid or unresolved links become `#`. Scalar data attributes use Go HTML escaping and sorted keys. Configure decorative icons through your SVG registry. Brand text is escaped and applications can override the brand view to use trusted markup.
- **Search.** Custom search forms submit to your app on the same origin. POST requires a CSRF token. Client-side sidebar menu search is deferred.
- **Assets.** Enable plugins with typed per-page values. Asset URLs use HTTPS or rooted paths and insecure URLs are omitted. Protocol-relative references normalize to HTTPS. The package omits PHP's Artisan installer commands and vendor asset publishing.
- **Auth.** The six forms match the tested PHP input fields and body classes. Their shared markup uses app-supplied CSRF and reset tokens and requires rooted actions. Auth routes and validation are application-owned.

See the [parity matrix](../parity.toml) for the status of each upstream ability.
