# Getting started

Install goblade-adminlte, register its embedded views, and render a dashboard with a sidebar and a highlighted report link.

Use Go 1.27 or later. The package uses GoBlade 0.10 and supports Laravel for Go 0.7 through its optional adapter.

```shellscript
go get github.com/bowerbird-si/goblade-adminlte
```

Save this as `main.go` in your app module. It prints a complete HTML page containing “Weekly reports.”

```go
package main

import (
    "fmt"
    "log"

    "github.com/bowerbird-si/goblade"
    "github.com/bowerbird-si/goblade-adminlte"
)

func main() {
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
    if err != nil {
        log.Fatal(err)
    }
    fmt.Print(page)
}
```

The example renders the shell with no external dependencies loaded by the browser. Add `core_assets` to the view data to style the shell and activate the sidebar controls. See [Assets and plugins](assets-and-plugins.md).

If you already use GoBlade inside Laravel for Go, pass `adminltelaravel.BladeOption()` to your existing `blade.Package`. See [Laravel for Go](laravel.md) for a request-scoped menu and an alternative package registration.
