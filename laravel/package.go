// Package laravel registers the AdminLTE PHP port in Laravel for Go.
package laravel

import (
	"context"

	"github.com/bowerbird-si/goblade-adminlte"
	blade "github.com/bowerbird-si/goblade/laravel"
	framework "go.laravel.com"
	"go.laravel.com/urls"
	"go.laravel.com/web"
)

// BladeOption attaches the PHP views and helpers to an existing Blade package.
// For example, install blade.Package(adminltelaravel.BladeOption()).
func BladeOption() blade.Option {
	return compose(blade.WithNamespace("adminlte", adminlte.Views()), blade.WithExtensions(adminlte.Helpers()...))
}

func compose[P any, O ~func(P)](options ...O) O {
	return func(settings P) {
		for _, option := range options {
			option(settings)
		}
	}
}

// Package installs Blade with the AdminLTE namespace, as PHP's
// AdminLteServiceProvider does. Pass Blade options such as blade.WithFS.
func Package(opts ...blade.Option) framework.Package {
	return blade.Package(append([]blade.Option{BladeOption()}, opts...)...)
}

// CompileMenu binds the PHP menu compiler to the current request URL,
// named routes and a named gate. Pass the same gate to blade.WithGate to share
// policy decisions with the app's Blade directives. A nil gate denies restricted items.
func CompileMenu(r *web.Request, menu adminlte.MenuBuilder, topnav bool, gate blade.Gate, bindings adminlte.Bindings, filters ...adminlte.Filter) adminlte.Menu {
	bindings.Authorize = nil
	if r == nil || r.Request == nil || r.URL == nil {
		return menu.Compile("", topnav, bindings, filters...)
	}
	if gate != nil {
		bindings.Authorize = func(ability string, model any) (bool, error) {
			return gate(r, ability, subjects(model)...)
		}
	}
	if bindings.Route == nil {
		bindings.Route = func(route adminlte.Route) string {
			return routeURL(r, route)
		}
	}
	return menu.Compile(r.FullURL(), topnav, bindings, filters...)
}

func subjects(model any) []any {
	switch value := model.(type) {
	case nil:
		return nil
	case []any:
		return value
	default:
		return []any{value}
	}
}

func routeURL(ctx context.Context, route adminlte.Route) (link string) {
	// urls.Route panics outside an application scope. A request used by
	// a standalone handler has no named-route generator.
	defer func() {
		if recover() != nil {
			link = ""
		}
	}()
	var params []any
	switch args := route.Arguments.(type) {
	case map[string]any:
		params = []any{urls.Params(args)}
	default:
		params = subjects(args)
	}
	link, _ = urls.Route(ctx, route.Name, params...)
	return link
}
