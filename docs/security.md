# Security

Understand how the package treats menu authorization, URL schemes, template escaping, form actions, asset integrity and application-owned markup.

The application owns the views, asset origins, authorization callbacks and icon markup. Keep these out of request-controlled configuration. Menu text, translations, badge text, errors and attribute values are escaped. A custom icon callback returns trusted HTML and must resolve an application-owned icon.

- Menu links accept HTTP(S) without embedded credentials, rooted paths and fragments. The final callback output is validated. Invalid links become `#`.
- Assets accept HTTPS and single-slash rooted paths. Protocol-relative preset references become HTTPS. Local paths reject traversal segments, including percent-encoded traversal. Integrity metadata must contain valid SHA-256, SHA-384 or SHA-512 digests. Crossorigin accepts the two browser CORS modes.
- Auth and search actions use same-origin rooted paths without fragments. POST forms require an app-generated token. The app validates it on the target route.
- Menu compilation caps nesting at 16 levels and visits at most 2,048 declarations. The JSON parser also caps input to 1 MiB. Active patterns are limited to 2,048 bytes and use Go's regular expression engine.

Keep independent route-level authorization. Hiding an entry affects the menu only. The package sends no network requests when resolving assets. The browser fetches resources from the locations you configure. If you use CDN presets, the referenced origins include `cdn.jsdelivr.net`, `cdnjs.cloudflare.com` and `cdn.datatables.net`. Match CSP rules to the assets your application uses. Serve the fixed theme initializer from an approved origin.

For the full model, see [Threat model](../THREAT_MODEL.md). Report vulnerabilities privately as described in the [security policy](../SECURITY.md).
