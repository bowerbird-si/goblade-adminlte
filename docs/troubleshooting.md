# Troubleshooting

Find common causes of missing menus, unresolved named routes, rejected form actions, missing styles and unset themes.

| Symptom | Check |
| --- | --- |
| Unknown view `adminlte::page` | Install `adminlte.Option` in standalone GoBlade, or use `adminltelaravel.Package` or `BladeOption` in Laravel. |
| A restricted item never appears | Compile the menu with a gate for the current request and check its subject and error. |
| A route renders as `#` | Confirm the route name and required parameters, then verify the generated URL is HTTP(S), a rooted path or a fragment. |
| No AdminLTE styles or sidebar controls | Pass `core_assets` from `AssetConfig.Page`. If using local paths, check that the host serves the files. |
| No stylesheet for a plugin | Check the activation key and final URL. Unknown file types and invalid integrity metadata are omitted. |
| Color mode does not follow the browser | Serve `ThemeInitJS()` and supply `Theme.InitURL`. Verify the CSP allows that script. |
| Auth form reports `ErrAuthAction` | Supply a single-slash rooted path such as `/login` without a fragment. |
| Auth form reports `ErrAuthToken` | Pass the app's nonempty CSRF token and, for reset forms, a reset token. |

For a view override, first confirm that the active Blade filesystem contains `vendor/adminlte/`. Laravel for Go's debug mode reads the live Blade directory even when you configure embedded production files.
