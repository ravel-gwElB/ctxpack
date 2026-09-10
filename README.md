# ctxpack

Pack retrieved snippets into a token-bounded context block.

## Quick start

```sh
git clone https://github.com/ravel-gwElB/ctxpack
cd ctxpack
go build -o ctxpack .
./ctxpack snippets/ --budget 2048
```

Sample output with a 96-token budget:

```text
CONTEXT budget=96 snippets=2 tokens=71

--- auth.md (18 tokens) ---
Use bearer tokens on the admin route.

--- retry.txt (37 tokens) ---
Retry idempotent GETs twice with backoff.

END CONTEXT
```

## How it works

Each file under `snippets/` with a `.txt`, `.md`, `.markdown`, or `.rst`
extension becomes one candidate snippet. Files are sorted by relative path,
then packed in order while the estimated token count fits.

Token count is a byte-based estimate: `ceil(len(trimmed body) / 4)`.
Every selected snippet also carries a small header cost. Hidden directories
and unsupported extensions are skipped.

## Options

| Flag | Default | Purpose |
| --- | --- | --- |
| `--budget` | `2048` | Maximum estimated tokens in the block |
| `--url` | none | Fetch an extra snippet; repeatable |
| `--timeout` | `5s` | Timeout for each HTTP fetch |

Exit codes: `0` success, `1` load/fetch/pack failure, `2` usage error.

## Output format

The first line reports the budget and selected totals. Each snippet is
delimited by a path and token header. The block ends with `END CONTEXT`.

## Project layout

```text
main.go          CLI flags and exit handling
packer.go        loading, packing, rendering, HTTP fetch
packer_test.go   unit and httptest coverage
```

## Development

```sh
gofmt -w .
go vet ./...
go test ./...
```

## Limits

The token estimate is intentionally simple and deterministic. It does not
call a model tokenizer. Packing is greedy and path-ordered; it does not rank
by relevance. The HTTP client only fetches one body per `--url`.

## License

MIT. See `LICENSE`.
