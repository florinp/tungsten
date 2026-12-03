A minimal Laravel for Go app with no admin package, for make_test.go: the
test copies it to a temporary directory, runs the make:tungsten-* generators
into the copy, then builds and tests it. bootstrap/app.go refers to
admin.AdminPanel, which make:tungsten-panel writes. go.mod.txt becomes
go.mod with a replace directive pointing at this repository.
