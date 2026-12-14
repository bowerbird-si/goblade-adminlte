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

func ExampleAuthConfig_Form() {
	form, err := (adminlte.AuthConfig{
		Kind: adminlte.SignIn, Action: "/login", CSRF: "example-token",
	}).Form()
	engine := goblade.NewEnvironment(adminlte.Option())
	page, renderErr := engine.Render("adminlte::auth.login", map[string]any{"adminlte_auth_form": form})
	fmt.Println(err, renderErr)
	fmt.Println(strings.Contains(page, `method="post" action="/login"`))
	// Output:
	// <nil> <nil>
	// true
}

func ExampleParseMenu() {
	builder, err := adminlte.ParseMenu([]byte(`[{"text":"Reports","url":"/reports","label":"New"}]`))
	compiled := builder.Compile("/reports", false, adminlte.Bindings{})
	fmt.Println(err, len(compiled.Items()), compiled.Items()[0].Active, compiled.Items()[0].Badge)
	// Output: <nil> 1 true New
}

func ExampleAssetConfig_Resolve() {
	cfg := adminlte.DefaultAssetConfig()
	url := cfg.Resolve("adminlte_css", false, "", adminlte.AssetHost{})
	fmt.Println(strings.HasPrefix(url.String(), "https://"))
	// Output: true
}
