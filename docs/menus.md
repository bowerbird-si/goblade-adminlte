# Menus

Build a reusable menu declaration and compile it for each request. The renderer uses the result to show active links, badges, search forms and accessible menus.

```go
menu := adminlte.MenuBuilder{
    {Header: true, Text: "Reports"},
    {Key: "weekly", Text: "Weekly", URL: "/reports/weekly", Badge: "2", BadgeColor: "info"},
}
compiled := menu.Compile("/reports/weekly", false, adminlte.Bindings{})
```

Pass `compiled.View()` to the shell as the `menu` value. `PageConfig.View` sets this key for you. The second argument to `Compile` controls whether ordinary sidebar links also appear in the left navbar. Use `Topnav`, `TopnavRight` and `TopnavUser` on individual items to assign them to navbar regions. Use `Section("sidebar")` for direct access to one region.

### Active state and permissions

A resolved link or explicit pattern can activate an entry. Use `ActiveRule{Patterns: []string{"/reports/*"}}` for descendants. Patterns containing a query are matched against the complete request query. Use `regex:/^reports\\/weekly$/` when you need an anchored match on the slash-trimmed path. Go regular expressions support the documented flags `i`, `m`, `s` and `u` (UTF-8 is already enabled). PCRE-only constructs such as lookaround and backreferences fail to match. Active children open their sidebar group.

`Bindings.Authorize` receives the declared ability and model. The first successful ability grants visibility. Errors and a missing checker hide restricted items. A failed gate on a parent hides its children. The application still checks permission on the destination route.

### Configure and edit menus

Use Go declarations or call `ParseMenu` with a JSON array containing PHP-style entries and header strings. For example, `["Reports", {"key":"weekly","text":"Weekly","url":"reports/weekly"}]` produces a heading and a link.

`Add` appends entries. `Edit("weekly", adminlte.After, item)` inserts after the first matching key. `Before`, `Inside` and `Remove` provide the other keyed operations. Numeric keys and string keys stay distinct, so `7` and `"7"` can address different entries. Share declarations read-only once the application starts serving requests.

A `Filter` can transform or remove a declaration after authorization. Treat objects nested in the declaration and model subjects as read-only. The compiler runs its link, active, class, label and data processing after custom filters. It also checks authorization on a transformed restricted entry before rendering it.

### Search and badges

Set `Search: &adminlte.Search{}` on an entry with a rooted `URL` such as `"/search"`. The default form uses GET and the input name `adminlteSearch`. For a POST form, set `Method: "post"` and supply the request's CSRF token in `CSRF`. Invalid or missing actions and POST forms with missing tokens are omitted. Use `TopnavRight` or `Topnav` to put the same form in the navbar.

Use `Badge` for plain badge text and `BadgeColor` for the Bootstrap color. Supported colors are primary, secondary, success, danger, warning, info, light and dark. Unknown colors use secondary. Data attribute values accept strings, numbers, booleans and null. Attribute names allow ASCII letters, digits, hyphens and underscores after the `data-` prefix.
