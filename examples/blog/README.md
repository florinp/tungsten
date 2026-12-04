# Blog: the Tungsten sample app

A Laravel for Go app with one admin panel at `/admin` and a `PostResource`
(`admin/`). It has no React of its own: everything under
`resources/js/components/tungsten`, `resources/js/pages/tungsten` and
`resources/js/tungsten.tsx` was installed by `laravel tungsten:install`.

## Running it

The admin UI is installed and committed, and `@tungsten-admin/core` comes
from npm:

```sh
cp .env.example .env && laravel key:generate
npm install
npm run build
laravel migrate:fresh --seed                          # test@example.com / password is an admin
laravel serve
```

To run it against unreleased builds of tungsten-core and tungsten-registry,
see [Running the sample app](../../README.md#running-the-sample-app) in the
main README.

The admin panel is at `/admin` (its own login, password reset, English and German) and the writers' panel at `/app` (the app's `/login`).

`go test ./...` runs the panel's tests (`tests/feature/admin_test.go`).
