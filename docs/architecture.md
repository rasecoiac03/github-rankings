# Architecture

`github-rankings` is a single Go binary. Commands parse flags, call one use case, and write the result.

## Packages

| Package | Role |
| --- | --- |
| `cmd` | Cobra commands, required flags, stdout or `--output`, and the empty-token check. |
| `internal/app` | Pull request, review, load, language, and commit rankings. Date ranges and the previous window live here. |
| `internal/gh` | GitHub REST client. Search paging, the 1000-result split, rate-limit waits, and 404 detection. |
| `internal/rank` | Sort by count, then name. `--top` keeps the first rows. |
| `internal/output` | Markdown, JSON, and CSV for a ranking and for a load report. |
| `internal/config` | Reads `GH_TOKEN` and `LOG_LEVEL`. |
| `internal/version` | Prints `dev` unless a release build sets the version. |

## Request flow

```mermaid
flowchart TD
  cli[github-rankings] --> cmd[cmd]
  cmd --> config[internal/config]
  cmd --> app[internal/app]
  cmd --> output[internal/output]
  app --> gh[internal/gh]
  app --> rank[internal/rank]
  gh --> api[GitHub REST API]
```

1. The process reads `GH_TOKEN`. An empty token stops the command before any GitHub call.
2. The command builds a query and asks `internal/app` for a ranking or a load report.
3. `internal/gh` searches issues or commits, lists reviews, or lists organization repositories.
4. `internal/rank` orders the counts. `internal/output` writes markdown, JSON, or CSV.
5. Progress for `reviewers` and `load` goes to stderr. The ranking stays on stdout.

## Search and limits

Pull requests and commits go through GitHub search. One org query avoids a request per repository.

GitHub search returns at most 1000 hits, and page 11 is an error. When a dated search reports more than 1000 hits and the range is longer than one day, the client splits the range in half and searches both sides. A single day that is still over 1000 is truncated, and the client logs a warning. `pulls` without `--date-range` cannot split; it stops at 1000 hits and does not log that warning.

A primary rate limit waits until the reset time. A secondary rate limit waits for `Retry-After`, or 30 seconds when that header is missing. After five attempts the command stops. Ctrl+C and SIGTERM cancel the wait. The HTTP client has no timeout of its own, so a rate-limit wait can finish.

`reviewers` and `load` fetch reviews with four workers. A missing pull request is skipped with a warning. Other review errors stop the command.

The client does not read GitHub's `incomplete_results` flag.
