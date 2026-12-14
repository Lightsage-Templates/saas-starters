# Tasklane monorepo (Bazel)

Backend services and shared libraries for Tasklane, a project tracker we sell to
teams. Everything builds and tests with Bazel 8 (bzlmod).

## Layout

- `services/api` - the Tasklane API server (Go): projects, members, tasks
- `libs/tasks` - task model, status rules and due-date logic (Go, unit tests)
- `libs/billing` - seat counting and plan limits (Go, unit tests)
- `tools/ci` - scripts CI calls
- `.github/workflows/ci.yml` - GitHub Actions: `bazel test //...` on every push and PR

## Build and test

```sh
bazel build //...
bazel test //...
bazel run //services/api   # http://localhost:8080
```

`.bazelrc` holds the shared flags. Put flags that are only for your machine in
`.bazelrc.user` (git-ignored); `.bazelrc` imports it at the end.

## Where we are

- CI runs on GitHub-hosted `ubuntu-latest` runners. A full `bazel test //...`
  takes about 35 minutes on a cold runner, and most PRs rebuild everything.
- Locally we only have a disk cache, so switching branches often means a long rebuild.
- There is no shared cache or remote execution yet.
