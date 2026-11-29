# Artifact Doctor for GitHub Actions

[![CLI and demo checks](https://github.com/vxxqv/gh-artifact-doctor/actions/workflows/ci.yml/badge.svg)](https://github.com/vxxqv/gh-artifact-doctor/actions/workflows/ci.yml)

Find out what happened to an expected build artifact before you rerun the workflow. Give Artifact Doctor a GitHub Actions run URL and the exact name your downstream job expects. It shows whether the artifact is available, missing, expired, or duplicated, along with the artifact IDs you can use to investigate.

[Try the browser demo](https://vxxqv.github.io/gh-artifact-doctor/) · [Replay a real failure without signing in](docs/case-study.md#replay-the-capture)

[Version 0.4.0 source archive and citation](https://doi.org/10.5281/zenodo.24665322)

## Install and diagnose

Install [GitHub CLI](https://cli.github.com/) and sign in with `gh auth login`. Then install the extension and pass it a workflow run URL.

```sh
gh extension install vxxqv/gh-artifact-doctor
gh artifact-doctor https://github.com/vxxqv/rational-route/actions/runs/46263619891 --expect github-pages
```

The command reads the public run’s current inventory. GitHub can expire or remove artifacts, so use the saved capture to reproduce what the tool observed at the time. [Saved Rational Route diagnosis](docs/case-study.md#replay-the-capture)

Use the run URL without an attempt suffix. Repeat `--expect` to check several artifact names in one run. Use `--format json` in scripts or `--format markdown` for [GitHub Actions job summaries](docs/playwright-shards.md#use-it-in-github-actions).

```sh
gh artifact-doctor https://github.com/OWNER/REPO/actions/runs/RUN_ID \
  --expect github-pages --expect test-results --format json
```

The extension calls GitHub’s read-only run and artifact APIs through `gh`. Your authenticated account needs access to the repository. Artifact archives stay on GitHub.

### Compare with an earlier run

Add `--baseline-run` to check the same expected artifact names in two runs. For example, compare a failed Pages deployment with an earlier successful deployment.

```sh
gh artifact-doctor https://github.com/vxxqv/rational-route/actions/runs/46263619891 \
  --baseline-run https://github.com/vxxqv/rational-route/actions/runs/46259287712 \
  --expect github-pages
```

[Read the comparison guide](docs/compare-runs.md) · [Try the saved example](https://vxxqv.github.io/gh-artifact-doctor/)

### Check all Playwright shard reports

When your workflow uploads the report from each shard as `blob-report-1`, `blob-report-2`, and so on, check the whole set at once.

```sh
gh artifact-doctor https://github.com/OWNER/REPO/actions/runs/RUN_ID --shards blob-report:4
```

Repeat `--shards PREFIX:COUNT` for other numbered groups or add `--expect NAME` for an individual artifact. [Replay a missing shard in the browser](https://vxxqv.github.io/gh-artifact-doctor/?case=shard) · [Add the check before merging reports](docs/playwright-shards.md)

## Read the diagnosis

| Status | Meaning |
| --- | --- |
| `available` | One unexpired artifact matches the name. |
| `missing` | The complete listing has no artifacts with that name. |
| `expired` | Matching artifacts exist in the listing and all are marked expired. |
| `duplicates` | More than one unexpired artifact matches the name. |

Exit code `0` means all expected artifacts are available. `1` means at least one expected artifact needs attention. `2` means the command could not produce a diagnosis, for example because GitHub denied access or the inventory was incomplete. A diagnosis for a run still in progress is provisional.

## Replay saved metadata offline

From this repository’s root, run the same checks against the saved Rational Route example. This mode needs no GitHub login or network access.

```sh
gh artifact-doctor --fixture examples/rational-route --expect github-pages --format json
```

See the [troubleshooting guide](docs/troubleshooting.md) for what to do with each result and how to capture your own example. For a source build, see [Contributing](CONTRIBUTING.md). Artifact Doctor is [MIT licensed](LICENSE).
