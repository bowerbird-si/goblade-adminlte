package laravel_test

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bowerbird-si/goblade-adminlte"
	adminltelaravel "github.com/bowerbird-si/goblade-adminlte/laravel"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"
)

func TestLaravelDashboard(t *testing.T) {
	files := fstest.MapFS{
		"reports.blade.html": {Data: []byte(`@extends('adminlte::page')
@section('content')<h1>Reports</h1>@endsection`)},
		"vendor/adminlte/partials/brand.blade.html": {Data: []byte(`<div data-override="app">{{ brand }}</div>`)},
	}
	gate := func(ctx context.Context, ability string, subjects ...any) (bool, error) {
		r, ok := ctx.(*web.Request)
		return ok && r.Header.Get("X-Test-Permission") == "allow" && ability == "view-reports" &&
			len(subjects) == 1 && subjects[0] == 41, nil
	}
	menu := adminlte.MenuBuilder{
		{Text: "Weekly", Route: adminlte.Route{Name: "reports.show", Arguments: map[string]any{"period": "weekly"}},
			Can: []string{"view-reports"}, Model: []any{41}},
		{Text: "Overview", URL: "/reports/weekly?tab=overview"},
	}
	layout := adminlte.DefaultLayout().View("en")
	for _, setup := range []struct {
		name string
		pkg  framework.Package
	}{
		{"package", adminltelaravel.Package(blade.WithFS(files), blade.WithGate(gate))},
		{"blade-option", blade.Package(blade.WithFS(files), adminltelaravel.BladeOption(), blade.WithGate(gate))},
	} {
		t.Run(setup.name, func(t *testing.T) {
			app, err := framework.New(framework.Options{
				Env: config.NewEnv(map[string]string{
					"APP_BASE_PATH": t.TempDir(), "APP_ENV": "production", "APP_URL": "http://localhost",
					"SESSION_DRIVER": "memory",
				}),
				Logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
				Packages: []framework.Package{setup.pkg},
				Middleware: func(m *framework.Middleware, _ *config.Config) {
					m.Remove(middleware.EncryptCookies{})
				},
				Routes: framework.Routes{Web: func(rt *routing.Router, _ *config.Config) {
					rt.Get("/reports/{period}", func(r *web.Request) *web.Response {
						compiled := adminltelaravel.CompileMenu(r, menu, layout.Topnav, gate, adminlte.Bindings{})
						return blade.View(r, "reports", (adminlte.PageConfig{Logo: adminlte.Logo{Text: "Analytics"}}).
							View(layout, compiled)).ToResponse()
					}).Name("reports.show")
					rt.Get("/login", func(r *web.Request) *web.Response {
						form, err := (adminlte.AuthConfig{Action: "/login", CSRF: "fixture-token"}).Form()
						if err != nil {
							return web.Fail(err)
						}
						data := (adminlte.PageConfig{CSRF: "fixture-token"}).View(layout, adminlte.Menu{})
						data["adminlte_auth_form"] = form
						return blade.View(r, "adminlte::auth.login", data).ToResponse()
					})
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := app.Close(); err != nil {
					t.Error(err)
				}
			})
			rec := httptest.NewRecorder()
			app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "http://localhost/login", nil))
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `method="post" action="/login"`) ||
				!strings.Contains(rec.Body.String(), `name="csrf-token" content="fixture-token"`) {
				t.Fatalf("auth view returned %d or missing form data", rec.Code)
			}

			for _, allowed := range []bool{false, true} {
				t.Run(fmt.Sprint(allowed), func(t *testing.T) {
					t.Parallel()
					req := httptest.NewRequest(http.MethodGet, "http://localhost/reports/weekly?tab=overview", nil)
					if allowed {
						req.Header.Set("X-Test-Permission", "allow")
					}
					rec := httptest.NewRecorder()
					app.ServeHTTP(rec, req)
					result := rec.Body.String()
					if rec.Code != http.StatusOK || !strings.Contains(result, `data-override="app">Analytics`) ||
						!strings.Contains(result, "<h1>Reports</h1>") ||
						!strings.Contains(result, `href="/reports/weekly?tab=overview" class="nav-link active" aria-current="page"`) ||
						strings.Contains(result, `href="http://localhost/reports/weekly" class="nav-link active"`) != allowed ||
						strings.Contains(result, ">Weekly ") != allowed {
						t.Fatalf("unexpected response %d: %s", rec.Code, result)
					}
				})
			}
		})
	}
}

func TestNilAndStandaloneRequest(t *testing.T) {
	menu := adminlte.MenuBuilder{
		{Text: "Route", Route: adminlte.Route{Name: "unknown"}},
		{Text: "Private", URL: "/private", Can: []string{"private"}},
	}
	request := web.NewRequest(httptest.NewRequest(http.MethodGet, "http://localhost/", nil))
	for _, r := range []*web.Request{nil, {}, request} {
		var gate blade.Gate
		result := adminltelaravel.CompileMenu(r, menu, false, gate, adminlte.Bindings{})
		if items := result.Items(); len(items) != 1 || items[0].Href.String() != "#" {
			t.Fatalf("unexpected report: %+v", items)
		}
	}
}

func ExamplePackage() {
	_ = adminltelaravel.Package(blade.WithFS(fstest.MapFS{}))
	// Output:
}

func ExampleBladeOption() {
	_ = blade.Package(blade.WithFS(fstest.MapFS{}), adminltelaravel.BladeOption())
	// Output:
}

func ExampleCompileMenu() {
	req := web.NewRequest(httptest.NewRequest(http.MethodGet, "http://localhost/reports", nil))
	menu := adminlte.MenuBuilder{{Text: "Reports", URL: "/reports"}}
	compiled := adminltelaravel.CompileMenu(req, menu, false, nil, adminlte.Bindings{})
	fmt.Println(len(compiled.Items()), compiled.Items()[0].Active)
	// Output: 1 true
}
