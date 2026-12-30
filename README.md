# json5 [![GoDoc](https://godoc.org/github.com/zamicol/json5?status.svg)](https://godoc.org/github.com/zamicol/json5) [![Build Status](https://github.com/zamicol/json5/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/zamicol/json5/actions/workflows/ci.yml)

- Fork of https://github.com/titanous/json5.

This is a Go package that implements decoding of
[JSON5](https://github.com/json5/json5). See [the
documentation](https://godoc.org/github.com/zamicol/json5) for usage information.

## Tests

Run tests and vet in both the root module and the nested `jstest` module:

```
./test.sh
```

`go test ./...` at the repository root also runs the `jstest` suite through
`TestJstestModule`. The JavaScript comparison tests live in `jstest` because
they depend on [otto](https://github.com/robertkrimen/otto); that nested module
keeps otto out of the root `go.mod`. Use `./test.sh` so `go vet` covers both
modules as well.

