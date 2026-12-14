package adminlte

import (
	"errors"
	"strings"
	"testing"

	"github.com/bowerbird-si/goblade"
)

func TestAuthEscapingAndValidation(t *testing.T) {
	const payload = `"><svg onload=alert(1)>`
	for _, test := range []struct {
		config AuthConfig
		want   error
	}{
		{AuthConfig{Action: "//outside.test", CSRF: "csrf"}, ErrAuthAction},
		{AuthConfig{Action: "/path#fragment", CSRF: "csrf"}, ErrAuthAction},
		{AuthConfig{Action: "/login", CSRF: " "}, ErrAuthToken},
		{AuthConfig{Action: "/reset", CSRF: "csrf", Kind: ResetPassword}, ErrAuthToken},
		{AuthConfig{Action: "/login", CSRF: "csrf", Kind: "unknown"}, ErrAuthKind},
	} {
		if _, err := test.config.Form(); !errors.Is(err, test.want) {
			t.Fatalf("form error %v, want %v", err, test.want)
		}
	}
	original, err := (AuthConfig{Action: `/login?from="settings"&tab=1`, CSRF: payload}).Form()
	if err != nil {
		t.Fatal(err)
	}
	form := original.WithOld("", payload, true).WithError("email", payload).WithError("_token", "ignored")
	engine := goblade.NewEnvironment(Option())
	out, err := engine.Render("adminlte::auth.login", object{"adminlte_auth_form": form})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out, "<svg") || strings.Contains(out, "ignored") || !strings.Contains(out, "checked") ||
		!strings.Contains(out, `aria-describedby="email-error"`) || !strings.Contains(out, "&lt;svg") ||
		strings.Contains(out, `autocomplete="current-password" class="form-control "  value=`) {
		t.Fatalf("unexpected form output: %s", out)
	}
	base, err := engine.Render("adminlte::auth.form", object{"adminlte_auth_form": original})
	if err != nil || strings.Contains(base, "email-error") || strings.Contains(base, " checked ") {
		t.Fatalf("original form mutated: %v %s", err, base)
	}
	var nilForm *AuthForm
	_, err = engine.Render("adminlte::auth.form", object{"adminlte_auth_form": nilForm})
	if err == nil {
		t.Fatal("typed nil form rendered")
	}
	if _, err := engine.Render("adminlte::page", object{"adminlte_auth_form": nilForm}); err != nil {
		t.Fatalf("typed nil optional form affected page: %v", err)
	}
}
