# Auth forms

Render sign-in, registration, password and email verification forms with app-owned POST targets, CSRF tokens, old input and validation messages.

```go
form, err := (adminlte.AuthConfig{
    Kind: adminlte.SignIn, Action: "/login", CSRF: "example-token",
}).Form()
if err != nil {
    return err
}
form = form.WithOld("", oldEmail, remember).WithError("email", message)
page, err := engine.Render("adminlte::auth.login", map[string]any{"adminlte_auth_form": form})
```

Replace the example token with a token from your application's CSRF middleware. The form must post to a rooted path on your origin. `ErrAuthAction` indicates an invalid target, `ErrAuthToken` indicates a missing CSRF or reset token, and `ErrAuthKind` indicates an unsupported form kind.

| Kind | Embedded view | Additional inputs |
| --- | --- | --- |
| `SignIn` | `adminlte::auth.login` | Email, password, remember |
| `Register` | `adminlte::auth.register` | Name, email, password, confirmation |
| `RequestReset` | `adminlte::auth.passwords.email` | Email |
| `ResetPassword` | `adminlte::auth.passwords.reset` | Reset token, email, password, confirmation |
| `ConfirmPassword` | `adminlte::auth.passwords.confirm` | Password |
| `VerifyEmail` | `adminlte::auth.verify` | CSRF token only |

All names use the common `adminlte::auth.form` layout. Pass the corresponding form value as `adminlte_auth_form` and add shell variables such as `brand` or `core_assets` as needed. `WithOld` preserves only name, email and remember input. Error messages are escaped. A password field always renders without a value. The application owns the authentication logic and routes.
