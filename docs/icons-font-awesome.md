# Menu icons

Pass your application's SVG registry to the menu compiler and use its registered names in sidebar and navbar items.

Set `MenuItem.Icon` to an application icon name such as `bi-house` and supply `Bindings.Icon`. The callback returns trusted markup for that icon. Include `class="nav-icon"`, `aria-hidden="true"` and `focusable="false"` on decorative SVGs. Give the corresponding link a text label so it has an accessible name.

You can use a fixed application SVG table or a registry such as [goblade-icons](https://oss.bowerbird.si/goblade-icons/). Keep the licences and any required attribution for icon sets you install. Select an icon by a registered name, and keep request-supplied SVG outside the trusted callback. A nil callback omits icons.
