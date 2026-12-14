# Asset and view provenance

The URL references in `resources/config/presets.json` come from Laravel-AdminLTE 4.1.0 at commit `a6b0e37d01ec317b2baf654a1d35d19419cfa85f`. The embedded templates implement its AdminLTE 4 layout conventions using GoBlade. The shell, partials and initializer were adapted from the MIT-licensed `oxblade-adminlte` twin. Upstream MIT notices are in `NOTICE`.

The module embeds the Blade templates, asset references and its static theme initializer. Applications serve the AdminLTE distribution, add-on scripts, fonts and other assets under their applicable licences.

The PHP case inputs live in `testdata/cases`. The fixture owner's outputs are synced unchanged under `testdata/conformance`. `testdata/differences.json` pins the exact PHP and Go outcome for protocol upgrades, HTML attribute serialization and rooted form actions.
