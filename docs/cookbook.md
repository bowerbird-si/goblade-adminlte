# Cookbook

Extend the shell, keep application view overrides in a dedicated directory and use a top-navigation layout for a page without a sidebar.

## Add a report card and load page-specific assets

Save the following as `dashboard.blade.html` in your Blade filesystem.

```blade
@extends('adminlte::page')
@section('title', 'Report <Q1>')
@section('content_header')<h1>Overview</h1>@endsection
@section('content')
    <x-adminlte::card title="Monthly"><p>Body</p></x-adminlte::card>
@endsection
@section('footer')<span>Footer slot</span>@endsection
@push('css')<link rel="stylesheet" href="/dashboard.css">@endpush
@push('js')<script src="/dashboard.js"></script>@endpush
```

The CSS stack follows the core and plugin styles. The JS stack follows the core and plugin scripts. Keep asset paths and script code in application-controlled templates. Supply a `core_assets` manifest to style the card with AdminLTE.

## Use top navigation and override branding

Start with `layout := adminlte.DefaultLayout()`, then set `layout.Topnav = true` and `layout.TopnavContainer = "container-xl"`. Compile your menu with the same `Topnav` value. Regular sidebar entries now appear in the left navbar. The layout links to `#navigation` for keyboard navigation in both modes.

To replace the brand markup, save this as `vendor/adminlte/partials/brand.blade.html` in the Blade filesystem. Pass the filesystem to `adminlte.Option(goblade.FSLoader(files))`, or use `blade.WithFS(files)` in Laravel.

```blade
<div class="brand-link">{{ brand }}</div>
```

Set `PageConfig.Logo.Text` before building the view data. The application override takes precedence over the embedded brand partial wherever it appears.
