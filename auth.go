package adminlte

import (
	"errors"
	"slices"
	"strings"
)

// AuthKind selects one of PHP's auth views.
type AuthKind string

const (
	// SignIn renders PHP's login form.
	SignIn AuthKind = "login"
	// Register renders PHP's registration form.
	Register AuthKind = "register"
	// RequestReset renders PHP's password reset request form.
	RequestReset AuthKind = "passwords.email"
	// ResetPassword renders PHP's password reset form.
	ResetPassword AuthKind = "passwords.reset"
	// ConfirmPassword renders PHP's password confirmation form.
	ConfirmPassword AuthKind = "passwords.confirm"
	// VerifyEmail renders PHP's resend-verification form.
	VerifyEmail AuthKind = "verify"
)

var (
	// ErrAuthAction indicates a missing or invalid same-origin form action.
	ErrAuthAction = errors.New("adminlte: auth action must be a rooted same-origin path")
	// ErrAuthToken indicates the application did not supply a required token.
	ErrAuthToken = errors.New("adminlte: auth form requires a nonempty token")
	// ErrAuthKind indicates the application selected an unsupported auth view.
	ErrAuthKind = errors.New("adminlte: unknown auth view")
)

// AuthConfig supplies app-owned inputs to PHP's auth UI.
type AuthConfig struct {
	// Kind selects the form. The default is SignIn.
	Kind AuthKind
	// Action is the same-origin POST target, for example "/login".
	Action string
	// CSRF is the token issued by the application's CSRF middleware.
	CSRF string
	// ResetToken is required for ResetPassword.
	ResetToken string
}

// AuthForm is immutable view data for PHP auth forms. Pass it as "adminlte_auth_form" to
// adminlte::auth.form or a named auth view. Use AuthConfig.Form to create it.
type AuthForm struct {
	action, title, classes, box string
	fields                      []authField
	remember                    bool
}

type authField struct {
	Name, Kind, Label, Autocomplete, Value, Error string
}

// Form builds a validated auth form. The app supplies and verifies tokens.
func (c AuthConfig) Form() (AuthForm, error) {
	if !rootedAction(c.Action) {
		return AuthForm{}, ErrAuthAction
	}
	if strings.TrimSpace(c.CSRF) == "" {
		return AuthForm{}, ErrAuthToken
	}
	f := AuthForm{action: c.Action, classes: "login-page bg-body-secondary", box: "login-box"}
	f.fields = []authField{{Name: "_token", Kind: "hidden", Value: c.CSRF}}
	email := authField{Name: "email", Kind: "email", Label: "Email", Autocomplete: "email"}
	password := authField{Name: "password", Kind: "password", Label: "Password", Autocomplete: "current-password"}
	newPassword := password
	newPassword.Autocomplete = "new-password"
	confirmation := authField{Name: "password_confirmation", Kind: "password", Label: "Confirm password", Autocomplete: "new-password"}
	switch c.Kind {
	case "", SignIn:
		f.title = "Sign in"
		f.fields = append(f.fields, email, password, authField{Name: "remember", Kind: "checkbox", Label: "Remember me"})
	case Register:
		f.title, f.classes, f.box = "Register", "register-page bg-body-secondary", "register-box"
		f.fields = append(f.fields, authField{Name: "name", Kind: "text", Label: "Name", Autocomplete: "name"},
			email, newPassword, confirmation)
	case RequestReset:
		f.title = "Send password reset link"
		f.fields = append(f.fields, email)
	case ResetPassword:
		if strings.TrimSpace(c.ResetToken) == "" {
			return AuthForm{}, ErrAuthToken
		}
		f.title = "Reset password"
		f.fields = append(f.fields, authField{Name: "token", Kind: "hidden", Value: c.ResetToken},
			email, newPassword, confirmation)
	case ConfirmPassword:
		f.title, f.classes, f.box = "Confirm password", "lockscreen bg-body-secondary", "lockscreen-wrapper"
		f.fields = append(f.fields, password)
	case VerifyEmail:
		f.title = "Resend verification email"
	default:
		return AuthForm{}, ErrAuthKind
	}
	return f, nil
}

// WithOld returns a copy with the old name, email and remember input restored,
// matching Laravel's old() helper in the PHP authentication views.
func (f AuthForm) WithOld(name, email string, remember bool) AuthForm {
	f.fields = slices.Clone(f.fields)
	for i, field := range f.fields {
		switch field.Name {
		case "name":
			f.fields[i].Value = name
		case "email":
			f.fields[i].Value = email
		}
	}
	f.remember = remember
	return f
}

// WithError returns a copy with a plain-text field validation message.
func (f AuthForm) WithError(field, message string) AuthForm {
	f.fields = slices.Clone(f.fields)
	for i, input := range f.fields {
		if input.Name == field && input.Kind != "hidden" {
			f.fields[i].Error = message
		}
	}
	return f
}

// String describes the form without printing submitted values or tokens.
func (f AuthForm) String() string { return "AdminLTE auth form" }

// GoString describes the form without printing submitted values or tokens.
func (f AuthForm) GoString() string { return "adminlte.AuthForm{…}" }

func authView(v any) (map[string]any, error) {
	switch f := v.(type) {
	case AuthForm:
		if f.action != "" {
			return map[string]any{"Title": f.title, "Classes": f.classes, "Box": f.box,
				"Action": f.action, "Fields": f.fields, "Remember": f.remember}, nil
		}
	case *AuthForm:
		if f != nil {
			return authView(*f)
		}
	}
	return nil, ErrAuthAction
}

func bodyClass(value any, fallback string) string {
	switch form := value.(type) {
	case AuthForm:
		if form.action != "" {
			return form.classes
		}
	case *AuthForm:
		if form != nil {
			return bodyClass(*form, fallback)
		}
	}
	return fallback
}
