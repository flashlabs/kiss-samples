# `t.Setenv` and parallel tests

Run both tests from this directory.

```sh
go test ./...
```

To reproduce the panic, add `t.Parallel()` immediately before `t.Run` in `TestLoadConfig` in `config_test.go`. Run the env test again.

```sh
go test -count=1 -run '^TestLoadConfig$' .
```

The call to `t.Setenv` panics because the enclosing test is parallel. Remove the added line to make the test pass again. The validation test can still run in parallel because it constructs its own config and leaves the process environment alone.
