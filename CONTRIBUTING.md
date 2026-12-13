# Contributing

Use Go 1.27.5 or later. Use Node.js 24 for the playground frontend. The Go suites can run independently of Node.js. LaraTempl integrates Laravel Go and templ and delegates their framework and compiler behavior to those upstream projects.

Clone the repository, run `go mod download` in both the root and `examples/playground`, and install the same compiler version that CI uses.

```sh
GOBIN="$PWD/.tools/templ-v0.3.1118" go install github.com/a-h/templ/cmd/templ@v0.3.1118
export TEMPL_TEST_BIN="$PWD/.tools/templ-v0.3.1118/templ"
go test ./...
go test -race ./...
go vet ./...
(cd examples/playground && go test ./... && go test -race ./... && go vet ./... && go build ./...)
```

Format changed Go files with `gofmt`. From `examples/playground`, use `"$TEMPL_TEST_BIN" fmt .` and `"$TEMPL_TEST_BIN" generate` and include generated Go alongside its templates. Run scaffolding checks in temporary directories and avoid committing generated demo pages, build outputs, or local environment files.

## Playground

From the repository root, prepare the playground once. Keep an existing `.env` and key.

```sh
cd examples/playground
cp .env.example .env
go run . key:generate
go run . templ:install
npm ci
npm run dev
```

In a second terminal, run `go run . templ:watch --serve` from the playground. Open the home page for Vite and public images, `/contact` for forms and flash messages, `/auth-demo` for the authentication demonstration, and `/native` for a Laravel HTML view. The feature tests exercise signed-in users through Laravel's test client.

For production verification, stop the development server so it removes the hot file, then run the same build and HTTP smoke test as CI.

```sh
npm ci
npm run build
LARATEMPL_TEST_VITE_BUILD="$PWD" go test ./tests/feature -run '^TestBuiltFrontend$' -count=1
```

Deploy the application binary with its `public/` directory, including the Vite manifest and versioned assets. See [asset configuration](docs/assets.md) and [the CLI fallback](docs/limitations.md).

Keep changes focused and cover behavior changes with regression tests. Explain public API, dependency, and security changes in the pull request.
