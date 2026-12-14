# Laravel for Go

Register the views alongside your Blade installation and compile the navigation in your request handler using the matched route and your app's policies.

Use `github.com/bowerbird-si/goblade-adminlte/laravel` as `adminltelaravel`. If your application installs Blade already, include `adminltelaravel.BladeOption()` among its options. For a fresh installation, add `adminltelaravel.Package(blade.WithFS(views))` to your application's `framework.Options.Packages`. Both setups register the namespace and honor overrides at `vendor/adminlte/` in the Blade filesystem.

In a route handler, call `CompileMenu` before rendering. It uses the request's full URL for active links and Laravel's URL generator for named routes. For route arguments, supply a `map[string]any`, a `urls.Params` value, or a slice of alternating parameter names and values.

```go
func reports(r *web.Request) *web.Response {
    layout := adminlte.DefaultLayout().View("en")
    menu := adminlte.MenuBuilder{
        {
            Text: "Weekly",
            Route: adminlte.Route{
                Name: "reports.show",
                Arguments: map[string]any{"period": "weekly"},
            },
            Can: []string{"view-reports"},
            Model: []any{41},
        },
    }
    compiled := adminltelaravel.CompileMenu(r, menu, layout.Topnav, checkPolicy, adminlte.Bindings{})
    data := adminlte.PageConfig{Logo: adminlte.Logo{Text: "Analytics"}}.View(layout, compiled)
    return blade.View(r, "reports", data).ToResponse()
}
```

The example assumes a named `reports.show` route, an application gate called `checkPolicy` with the `blade.Gate` signature, and a `reports` view that extends `adminlte::page`. Pass the same gate to `blade.WithGate` to use it in ordinary Blade authorization directives. The gate receives the live request context and the subjects from the menu item's `Model`. Missing permissions and errors hide the item. Route handlers and middleware still enforce access independently.

An unresolved route results in `#`. Set `Bindings.Route` to supply a different resolver, or `Bindings.Translate` to translate menu text before Blade escapes it. For auth forms, pass your application's session token in `AuthConfig.CSRF`. See [Auth forms](auth-forms.md).
