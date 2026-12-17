# github-rankings

[![CI](https://github.com/rasecoiac03/github-rankings/actions/workflows/ci.yml/badge.svg)](https://github.com/rasecoiac03/github-rankings/actions/workflows/ci.yml)

Rank activity in a GitHub organization over a date range.

## Install

Requires Go 1.26 or newer.

```bash
go install github.com/rasecoiac03/github-rankings@latest
```

Tagged releases also publish binaries for Linux, macOS, and Windows (amd64 and arm64):

https://github.com/rasecoiac03/github-rankings/releases

```bash
github-rankings version
```

## Usage

Export a GitHub token that can read the organization:

```bash
export GH_TOKEN=github_pat_...
```

`GH_TOKEN` is required. The command exits before calling GitHub when it is unset.

Rank pull request authors:

```bash
github-rankings pulls --org my-org --date-range 2024-01-01..2024-01-31
```

`--org` is required. `--date-range` uses `yyyy-MM-dd..yyyy-MM-dd` and is inclusive. Omit it to search without a creation date. `--user` limits the search to one author.

A date range is a single search (`created:start..end`). GitHub search returns at most 1000 matches, so a range that would exceed that is split until each query fits. Ctrl+C cancels the command.

The ranking is markdown on stdout. `--format` also accepts `json` and `csv`. `--output` writes that ranking to a file instead. Logs go to stderr. `LOG_LEVEL` defaults to `info` (`debug`, `info`, `warn`, `error`).

`--exclude` drops logins from the ranking. The default is `snyk`. Pass the flag again to exclude someone else (`--exclude snyk --exclude dependabot`).

Rank reviewers in the same range. `--exclude-author` skips a review the pull request author left on their own pull request:

```bash
github-rankings reviewers --org my-org --date-range 2024-01-01..2024-01-31 --exclude-author
```

Example output from the fixture in `internal/output` (not a live GitHub query):

```text
| user | count |
| ---- | ----- |
| amy | 12 |
| bob | 4 |
```

## Commands

- `pulls` — pull requests by author
- `reviewers` — reviews by reviewer. Requires `--date-range`.
- `repos languages` — repositories by primary language. Archived repositories are skipped unless `--include-archived` is set.
- `repos activity` — repositories by commits in `--date-range` (change frequency).

```bash
github-rankings repos languages --org my-org
github-rankings repos activity --org my-org --date-range 2024-01-01..2024-01-31
```

## Flags

| Command | Required | Other flags |
| --- | --- | --- |
| `pulls` | `--org` | `--user`, `--date-range`, `--exclude` (default `snyk`), `--get-reviews` |
| `reviewers` | `--org`, `--date-range` | `--exclude` (default `snyk`), `--exclude-author` |
| `repos languages` | `--org` | `--include-archived` |
| `repos activity` | `--org`, `--date-range` | |
| `version` | | |

`--format` (`markdown`, `json`, or `csv`) and `--output` apply to every ranking command.

## Design

`cmd` parses flags and writes the ranking. `internal/app` decides what to count. `internal/gh` is the GitHub client behind an interface, so the flows are tested with a fake. `internal/rank` sorts rows (count descending, name ascending). `internal/output` renders markdown, JSON, and CSV. `internal/config` reads `GH_TOKEN` and `LOG_LEVEL` when the command runs. `internal/version` is the string set by `-ldflags` in a release build.

Pull requests and commits use the Search API: one query can name the organization and the date range. Walking every repository would be a request per repo.

Search returns at most 1000 matches. When the reported total is higher and the range covers more than one day, the range is split in half and both halves are queried again. A single day that still exceeds 1000 is kept as returned, and the command logs a warning. The same split is used for `created:` (pull requests) and `committer-date:` (commits).

A primary rate limit waits until the reset time. A secondary limit waits for `Retry-After`, or 30 seconds when GitHub omits it. Each request is retried at most five times. The wait uses the command context, so Ctrl+C stops it. The HTTP client has no deadline of its own; a client-wide timeout would cut off that wait.
