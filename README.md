<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/banner-dark.svg">
    <img src="docs/assets/banner-light.svg" alt="github-rankings" width="960">
  </picture>
</p>

# github-rankings

[![CI](https://github.com/rasecoiac03/github-rankings/actions/workflows/ci.yml/badge.svg)](https://github.com/rasecoiac03/github-rankings/actions/workflows/ci.yml)
[![Go](https://img.shields.io/github/go-mod/go-version/rasecoiac03/github-rankings)](go.mod)
[![Release](https://img.shields.io/github/v/release/rasecoiac03/github-rankings)](https://github.com/rasecoiac03/github-rankings/releases)
[![License](https://img.shields.io/github/license/rasecoiac03/github-rankings)](LICENSE)

Count pull requests, see who reviewed them, and measure how long a pull request waited for a first review. The commands talk to one GitHub organization and print a ranking.

```bash
github-rankings load --org my-org --date-range 2024-01-01..2024-01-31
github-rankings reviewers --org my-org --date-range 2024-01-01..2024-01-31
```

![Demo of version, help, and fixture tables](docs/assets/demo.gif)

The recording shows `version`, `--help`, and fixture tables from `docs/demo`. Those tables are not a live GitHub query.

## Contents

- [Install](#install)
- [Quick start](#quick-start)
- [Commands](#commands)
- [Export](#export)
- [Token](#token)
- [How the counts work](#how-the-counts-work)
- [Limits](#limits)
- [Development](#development)
- [Roadmap](#roadmap)

## Install

Go 1.26 or newer.

```bash
go install github.com/rasecoiac03/github-rankings@latest
```

Release binaries for linux, macOS, and Windows, on amd64 and arm64, are on the [releases page](https://github.com/rasecoiac03/github-rankings/releases). `github-rankings version` prints `dev` for a local build.

## Quick start

Set a token that can read the organization. An empty `GH_TOKEN` stops the command before any GitHub call.

```bash
export GH_TOKEN=github_pat_...
github-rankings pulls --org my-org --date-range 2024-01-01..2024-01-31
```

`--date-range` is inclusive, `yyyy-MM-dd..yyyy-MM-dd`. The ranking goes to stdout. Logs go to stderr. `LOG_LEVEL` defaults to `info`.

## Commands

| Command | Required | Other flags |
| --- | --- | --- |
| `pulls` | `--org` | `--user`, `--date-range`, `--exclude` (default `snyk`) |
| `reviewers` | `--org`, `--date-range` | `--exclude` (default `snyk`), `--exclude-author` |
| `load` | `--org`, `--date-range` | `--exclude` (default `snyk`), `--compare` |
| `repos languages` | `--org` | `--include-archived`, `--include-forks` |
| `repos activity` | `--org`, `--date-range` | |
| `version` | | |

`--format`, `--output`, and `--top` work on every ranking command. `--format` is `markdown`, `json`, or `csv`. `--output` writes a file instead of stdout. `--top 10` keeps the first ten rows. The default, `0`, keeps all of them.

`--exclude` drops logins. The default is `snyk`. Pass it again for another login: `--exclude snyk --exclude dependabot`.

`reviewers` prints `reviews 40/900` on stderr while it fetches reviews. `load` prints `load 40/900` the same way.

```bash
github-rankings pulls --org my-org --user amy --date-range 2024-01-01..2024-01-31
github-rankings reviewers --org my-org --date-range 2024-01-01..2024-01-31 --exclude-author
github-rankings load --org my-org --date-range 2024-01-01..2024-01-31 --compare
github-rankings repos languages --org my-org
github-rankings repos activity --org my-org --date-range 2024-01-01..2024-01-31
github-rankings version
```

`repos languages` skips archived repositories unless you pass `--include-archived`, and skips forks unless you pass `--include-forks`. `repos activity` searches commits with `fork:false`.

## Export

Markdown is the default. The tables below are fixtures from `docs/demo`, not a live GitHub query.

```bash
go run ./docs/demo
```

```text
| user | count |
| ---- | ----- |
| amy | 12 |
| bob | 4 |
```

```bash
github-rankings pulls --org my-org --date-range 2024-01-01..2024-01-31 --format json
github-rankings pulls --org my-org --date-range 2024-01-01..2024-01-31 --format csv --output ranking.csv
```

```json
[
  {
    "name": "amy",
    "count": 12
  },
  {
    "name": "bob",
    "count": 4
  }
]
```

```csv
user,count
amy,12
bob,4
```

`load` markdown and JSON include the totals and the wait. CSV is only the first-reviewer table.

```text
pull requests opened: 18
with a first review: 15
still waiting: 3

median wait: 6.5 hours
p90 wait: 28.0 hours
top two reviewers: 60.0%

| user | count |
| ---- | ----- |
| cara | 9 |
| dee | 6 |
```

## Token

The process reads `GH_TOKEN` and sends it as a bearer token. The code only checks that the value is non-empty. It does not request or inspect scopes. A token that cannot read the organization fails on the first GitHub call.

The token needs read access to the organization, its repositories, its pull requests, and commit search. A fine-grained token needs those read permissions.

## How the counts work

`pulls` counts pull request authors. With `--date-range`, the search uses `created:`. Without it, every matching pull request in the organization is a candidate, up to GitHub's search cap. The query is `is:pr archived:false`. Fork pull requests can still appear.

`reviewers` searches pull requests with `updated:`, then keeps reviews whose `SubmittedAt` falls on a day in the range. An older pull request updated in the window still counts. One person counts once per pull request. Pending and dismissed reviews are left out. `--exclude-author` skips a review the author left on their own pull request.

`load` looks at pull requests opened in the range. The first review is the earliest `APPROVED`, `CHANGES_REQUESTED`, or `COMMENTED` review that is not from the author and not from an excluded login. A review after the last day still counts. Wait time is `SubmittedAt` minus the pull request `CreatedAt`. A pull request with no such review is still waiting, and stays out of the median and the p90. An even median is the average of the two middle waits. The p90 index is `ceil(0.9 * n) - 1`.

`--compare` repeats the same measurement on the previous window of the same inclusive day length. `2024-03-01..2024-03-31` compares with `2024-01-30..2024-02-29`. The report shows both sides and how the median, the p90, and the waiting count changed.

`repos languages` counts each repository's primary language. A repository with no language is counted as `Unknown`. `repos activity` counts commits by `committer-date`.

Rankings sort by count descending, then name ascending.

## Limits

GitHub search returns at most 1000 hits, and page 11 is an error. When a dated search reports more than 1000 hits and the range is longer than one day, the range is split in half and both halves are searched again. A single day that is still over 1000 comes back truncated, with a warning. `pulls` without `--date-range` cannot split that way.

A primary rate limit waits until reset. A secondary one uses `Retry-After`, or 30 seconds when the header is missing. After five attempts the command stops. Ctrl+C and SIGTERM cancel the wait. The HTTP client has no timeout of its own, or that timeout would cut the wait short.

A missing pull request is skipped with a warning. Other review errors stop the command.

More detail is in [docs/architecture.md](docs/architecture.md). The demo tape is [docs/demo.tape](docs/demo.tape). It runs `version`, `--help`, and the fixture program. It does not call GitHub.

## Development

```bash
make build
make test
make vet
make lint
make fmt
```

`make lint` needs golangci-lint v2.16.0, the version CI uses. See [CONTRIBUTING.md](CONTRIBUTING.md).

## Roadmap

These are not implemented:

- Exclude fork pull requests from pull request search.
- Warn when GitHub search returns `incomplete_results`.
- Record a run against a public organization.

## License

[MIT](LICENSE)
