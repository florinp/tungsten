# Blog: the Tungsten sample app

A Laravel for Go app with one admin panel at `/admin` and a `PostResource`
(`admin/`). It has no React of its own: everything under
`resources/js/components/tungsten`, `resources/js/pages/tungsten` and
`resources/js/tungsten.tsx` was installed by `laravel tungsten:install`.

## Running it

Until `@tungsten-admin/core` and the registry are published, both are built
from checkouts of tungsten-core and tungsten-registry next to this repository:

```sh
# from the directory that holds tungsten, tungsten-core and tungsten-registry
(cd tungsten-core && npm install && npm pack)         # tungsten-admin-core-1.0.0-rc.1.tgz
node tungsten-registry/scripts/build-local.mjs        # tungsten-registry/dist/<item>.json

cd tungsten/examples/blog
cp .env.example .env && laravel key:generate
npm install
laravel tungsten:install \
  --registry ../../../tungsten-registry/dist \
  --core ../../../tungsten-core/tungsten-admin-core-1.0.0-rc.1.tgz
npm run build
laravel migrate:fresh --seed                          # test@example.com / password is an admin
laravel serve
```

The admin panel is at `/admin` (its own login, password reset, English and German) and the writers' panel at `/app` (the app's `/login`).

`go test ./...` runs the panel's tests (`tests/feature/admin_test.go`).
