# json5 [![GoDoc](https://godoc.org/github.com/zamicol/json5?status.svg)](https://godoc.org/github.com/zamicol/json5) [![Build Status](https://github.com/zamicol/json5/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/zamicol/json5/actions/workflows/ci.yml)

- Fork of https://github.com/titanous/json5.

This is a Go package that implements decoding of
[JSON5](https://github.com/json5/json5). See [the
documentation](https://godoc.org/github.com/zamicol/json5) for usage information.

## Tests

Root module tests have no third-party dependencies:

```
go test ./...
```

JavaScript comparison tests live in the nested `jstest` module, which depends on
[otto](https://github.com/robertkrimen/otto):

```
cd jstest && go test ./...
```

