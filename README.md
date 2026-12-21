# github-rankings

[![CI](https://github.com/rasecoiac03/github-rankings/actions/workflows/ci.yml/badge.svg)](https://github.com/rasecoiac03/github-rankings/actions/workflows/ci.yml)

Rank pull requests, reviews, and repos in a GitHub org.

## Install

Go 1.26 or newer.

```bash
go install github.com/rasecoiac03/github-rankings@latest
```

Release binaries (linux, macOS, windows; amd64 and arm64) are on the [releases page](https://github.com/rasecoiac03/github-rankings/releases). `github-rankings version` prints `dev` for a local build.

## Usage

Set a token that can read the org. If `GH_TOKEN` is empty the command exits before calling GitHub.

```bash
export GH_TOKEN=github_pat_...
github-rankings pulls --org my-org --date-range 2024-01-01..2024-01-31
```

`--date-range` is inclusive, `yyyy-MM-dd..yyyy-MM-dd`. On `pulls` you can omit it. `--user` keeps a single author.

The table goes to stdout as markdown. `--format json` and `--format csv` are the other two, and `--output` writes a file instead. Logs go to stderr. `LOG_LEVEL` defaults to `info`.

`--exclude` drops logins from the result. The default is `snyk`, mostly to keep the bot out. Pass it again for someone else: `--exclude snyk --exclude dependabot`.

`pulls` uses the day the pull request was opened. `reviewers` uses the day the review was submitted, so an older pull request updated in the window still counts. One person counts once per pull request. Pending and dismissed reviews are left out. `--exclude-author` skips a review the author left on their own pull request.

```bash
github-rankings reviewers --org my-org --date-range 2024-01-01..2024-01-31 --exclude-author
```

Sample from the fixture in `internal/output` (not a live GitHub query):

```text
| user | count |
| ---- | ----- |
| amy | 12 |
| bob | 4 |
```

Repos by language, and by commits in the range:

```bash
github-rankings repos languages --org my-org
github-rankings repos activity --org my-org --date-range 2024-01-01..2024-01-31
```

`repos languages` skips archived repos unless you pass `--include-archived`, and skips forks unless you pass `--include-forks`. `repos activity` leaves forks out. A missing pull request is skipped with a warning; other review errors still stop the command.

How long a pull request waited for its first review, and who gave it:

```bash
github-rankings load --org my-org --date-range 2024-01-01..2024-01-31
```

`load` looks at pull requests opened in the range. The first review is the earliest one that is not from the author and not from an excluded login. A review after the last day still counts. A pull request with no such review is still waiting, and stays out of the median. The median and p90 are in hours.

`--compare` repeats the same measurement on the window just before, of the same length. January compares with December. A 31-day March compares with 30 January through 29 February. The report shows both sides and how the median, the p90, and the waiting count changed.

## Flags

| Command | Required | Other flags |
| --- | --- | --- |
| `pulls` | `--org` | `--user`, `--date-range`, `--exclude` (default `snyk`) |
| `reviewers` | `--org`, `--date-range` | `--exclude` (default `snyk`), `--exclude-author` |
| `load` | `--org`, `--date-range` | `--exclude` (default `snyk`), `--compare` |
| `repos languages` | `--org` | `--include-archived`, `--include-forks` |
| `repos activity` | `--org`, `--date-range` | |
| `version` | | |

`--format`, `--output`, and `--top` work on every ranking command. `--top 10` keeps the first ten rows. The default, `0`, keeps all of them.

`reviewers` prints `reviews 40/900` on stderr while it fetches, so a long run is not silent. `load` prints `load 40/900` the same way. The ranking itself stays on stdout.

For `load`, markdown and JSON include the totals and the wait. CSV is only the table of who gave the first review.

## Notes

PRs and commits go through search (`created:` and `committer-date:`), one query for the org and the range. Listing every repo would be a request per repo.

GitHub only gives back the first 1000 hits, and page 11 is an error. When the total is higher and the range is longer than a day, the range is split in half and both halves are searched again. A single day that is still over 1000 comes back truncated, with a warning.

A primary rate limit sleeps until reset. A secondary one uses `Retry-After`, or 30s when the header is missing. After five tries it stops. Ctrl+C cancels the sleep. The HTTP client has no timeout of its own, or that timeout would cut the wait short.
