# Blog: the Tungsten sample app

A Laravel for Go app with one admin panel at `/admin` and a `PostResource`
(`admin/`). It has no React of its own: everything under
`resources/js/components/tungsten`, `resources/js/pages/tungsten` and
`resources/js/tungsten.tsx` was installed by `laravel tungsten:install`.

## Running it

Until `@tungsten-admin/core` and the registry are published, both are built
from this repository:

```sh
# from the repository root
(cd packages/core && npm install && npm pack)       # tungsten-admin-core-0.1.0.tgz
(cd registry && node build.mjs)                       # registry/public/<style>/*.json
python3 -m http.server 8765 -d registry/public &      # serves the registry

cd examples/blog
cp .env.example .env && laravel key:generate
npm install
laravel tungsten:install \
  --registry 'http://localhost:8765/{style}/{name}.json' \
  --core ../../packages/core/tungsten-admin-core-0.1.0.tgz
npm run build
laravel migrate:fresh --seed                          # test@example.com / password is an admin
laravel serve
```

The admin panel is at `/admin` (its own login, password reset, English and German) and the writers' panel at `/app` (the app's `/login`).

`go test ./...` runs the panel's tests (`tests/feature/admin_test.go`).
