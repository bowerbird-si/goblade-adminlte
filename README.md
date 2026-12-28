# goblade-adminlte

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/goblade-adminlte/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/goblade-adminlte/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/goblade-adminlte) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/goblade-adminlte/) [![PHP parity: core](https://img.shields.io/badge/parity-core%20%C2%B7%2030%20fixtures-green?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`jeroennoten/laravel-adminlte`](https://github.com/jeroennoten/Laravel-AdminLTE) for AdminLTE 4 dashboards, request-local menus, assets and auth views. Community package, not affiliated with Laravel.

## Quick start

```shellscript
go get github.com/bowerbird-si/goblade-adminlte
```

```go
package adminlte_test

import (
	"fmt"
	"strings"

	"github.com/bowerbird-si/goblade"
	"github.com/bowerbird-si/goblade-adminlte"
)

func Example() {
	views := goblade.MemoryLoader(map[string]string{
		"dashboard": `@extends('adminlte::page')
@section('title', 'Reports')
@section('content')<h1>Weekly reports</h1>@endsection`,
	})
	engine := goblade.NewEnvironment(adminlte.Option(views))
	layout := adminlte.DefaultLayout().View("en")
	menu := adminlte.MenuBuilder{{Text: "Weekly", URL: "/reports"}}
	data := adminlte.PageConfig{}.View(layout, menu.Compile("/reports", layout.Topnav, adminlte.Bindings{}))

	page, err := engine.Render("dashboard", data)
	fmt.Println(err)
	fmt.Println(strings.Contains(page, "<h1>Weekly reports</h1>"))
	fmt.Println(strings.Contains(page, `aria-current="page"`))
	// Output:
	// <nil>
	// true
	// true
}
```

CI runs this [example](example_test.go). Add `core_assets` to style the shell and activate its controls.

## PHP parity

<!-- kit:parity -->
Follows [jeroennoten/laravel-adminlte](https://github.com/jeroennoten/Laravel-AdminLTE) 4.1.0 (commit `a6b0e37d01ec`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| core | 237 | 56 | 32 | 149 | 30 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/goblade-adminlte/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- The shell uses explicit data, an external theme initializer and in-place disclosures for nested navbar groups. The loading status and card are small views. PHP widget options, theme persistence, full-screen preloaders, right offcanvas, iframe mode and Livewire integration are outside this release.
- Menus use app-supplied URL, route, translation and policy callbacks. Missing authorization hides restricted entries. Go filters replace PHP filters and the menu event. Active patterns use Go regular expressions. Data attributes are validated and sorted. Branding uses plain text, and icons use trusted SVGs from the app's registry.
- Search submits to an app-owned rooted action, with a CSRF token for POST. PHP's client-side sidebar menu search is deferred.
- Plugin activation uses typed page overrides. Asset URLs require HTTPS or a rooted path, and protocol-relative CDN references become HTTPS. The package leaves vendor assets and installers to the application.
- The six auth views use a common form with app-owned rooted actions and tokens.

The [migration guide](docs/migrating-from-php.md) maps PHP configuration to the Go API.

## Installation and configuration

Use [Getting started](docs/getting-started.md) for standalone GoBlade or [Laravel for Go](docs/laravel.md) for the adapter. See [Assets and plugins](docs/assets-and-plugins.md) for the browser dependencies.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/goblade-adminlte` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
30 tests · 30 PHP fixtures · 2 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [jeroennoten/laravel-adminlte](https://github.com/jeroennoten/Laravel-AdminLTE) and [AdminLTE](https://github.com/ColorlibHQ/AdminLTE). Their licence notices are in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->
