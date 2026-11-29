# Troubleshoot a workflow artifact

Start with the artifact name configured in the workflow step that consumes it. Names are matched exactly. For GitHub Pages that is usually `github-pages`.

| Result | What to inspect next |
| --- | --- |
| `available` | Verify the consuming job uses the same name and run and starts after the upload completes. The diagnosis describes the inventory when it was read. |
| `missing` | Check whether the upload step ran, whether it found files to upload, and which name it used. For an in-progress run, wait for the upload job to finish and check again. |
| `expired` | Check the workflow’s retention setting and whether you need a new build that produces the artifact. GitHub may eventually remove expired records from the listing. |
| `duplicates` | Check upload steps and retry logs before starting another attempt. Compare the IDs and timestamps and find where the same name has been reused. |

Artifact Doctor reports run-level evidence. Use workflow logs to establish ordering or connect an upload to a specific job or attempt. A snapshot can describe artifacts that have expired since it was taken. [GitHub Actions artifacts documentation](https://docs.github.com/en/actions/concepts/workflows-and-actions/workflow-artifacts)

Use an earlier run as a reference when you need to see how the artifact inventory differs between runs. [Compare two workflow runs](compare-runs.md)

## Save a snapshot for offline use

Replace `OWNER`, `REPO` and `RUN_ID`, then save the run metadata and every artifact page. The example below uses a POSIX shell.

```sh
mkdir -p snapshot
gh api repos/OWNER/REPO/actions/runs/RUN_ID > snapshot/run.json
gh api --paginate --slurp 'repos/OWNER/REPO/actions/runs/RUN_ID/artifacts?per_page=100' > snapshot/artifacts.json
gh artifact-doctor --fixture snapshot --expect github-pages --format json
```

If the run is changing, capture a new snapshot after it finishes. Review saved metadata before sharing it. Repository names, artifact names and commit hashes can reveal details about private projects.

## Read the JSON report

JSON reports include `schemaVersion`, `run`, `inventory` and `checks`. Use the per-name `checks[].status` values to decide what to do next. `run.final` indicates whether GitHub marked the run complete. `run.reportedAttempt` reflects the run metadata. Individual artifact records may include IDs, size, timestamps and digests returned by GitHub. An invalid or incomplete inventory returns an error on standard error with exit code `2`.
