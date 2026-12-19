# Contributing to SmartSync

Target the ZarinLab fork’s `main` branch. Keep each change focused, include a regression test and describe any change to stored data, HTTP behavior or recovery. Follow the [code of conduct](CODE_OF_CONDUCT.md) and [security reporting guide](SECURITY.md).

## Verify a change

Stage the dependencies in the [build guide](BUILDING.md). Run these checks from the repository root with Python 3.10 or later and ShellCheck. The race detector needs a native Go toolchain with CGO and a C compiler.

```sh
./scripts/check.sh
python3 scripts/check_docs.py
shellcheck scripts/*.sh
CGO_ENABLED=1 GOPROXY=off go test -race -mod=readonly ./...
```

Use `gofmt` on edited Go files. Keep generated Wire output separate from manual edits. Check the [container build and smoke test](BUILDING.md#build-and-test-the-image) before submitting runtime changes.

[CI](.github/workflows/build.yml) checks scripts, guide links, modules, formatting, vet, tests, the Linux image and isolated startup. It runs on pushes to main, manually and on same-repository pull requests targeting main. Maintainers review fork changes before running them on a trusted branch.

Use synthetic fixtures. Include exact commands and expected results, and distinguish local tests from live deployment observations.
