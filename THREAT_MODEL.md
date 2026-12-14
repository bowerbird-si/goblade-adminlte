# AdminLTE dashboard threat model

## Trust boundaries

The application owns executable templates, configured asset origins, icon markup, filters and policy callbacks. The renderer receives request URLs, old form values, validation messages and translated strings as data. It escapes those values in quoted HTML attributes and element text. Values explicitly marked as trusted HTML by the application carry that application's trust.

## Risks and controls

| Risk | Control |
| --- | --- |
| Script execution via navigation or assets | Validate the final URL after route lookup, host callbacks and version substitution. Accept only the documented schemes. Escape quoted attributes and validate dynamic data attribute names. |
| Dependency substitution | Allow rooted paths and HTTPS references in the asset manifest. Validate SRI and crossorigin before emitting tags. Applications choose origins, integrity hashes and browser CSP policy. |
| Off-origin form submission | Accept single-slash rooted form actions without fragments. Require CSRF tokens for POST and reset tokens for reset forms. The application enforces validation, rate limits and authorization on the destinations. |
| Private navigation visible to another request | Compile a fresh result for each request. Deny when the gate is unavailable or errors. Use a shared menu declaration in read-only mode. |
| Path traversal in a local asset lookup | Validate the configured path before passing it to the host. The host constrains filesystem access and controls public path and symlink handling. |
| Large or cyclic menu input | Bound JSON inputs to 1 MiB, traversal to 16 levels and 2,048 items, and active pattern size to 2,048 bytes. Use the Go regexp engine for active rules. GoBlade enforces its own render budgets. |
| Theme script injection | Serve a static initializer. The browser selects the authored mode or OS preference. Request data stays out of inline script and style bodies. |

The tests replay PHP fixtures, exercise output escaping, check unsafe actions and manifest entries, and render mixed-permission menus concurrently. URL and menu fuzz targets exercise parser invariants. The application is responsible for the rendered page's authorization, CSRF handling, CSP and public resource hosting.

See [Security policy](SECURITY.md) for the disclosure channel.
