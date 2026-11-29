# One Pages run, two artifact failures

Rational Route’s Pages deployment failed with an empty artifact lookup. The retry failed again, this time because the deploy action found two artifacts named `github-pages`. Both log messages came from the same [GitHub Actions run, `46263619891`](https://github.com/vxxqv/rational-route/actions/runs/46263619891).

| Evidence | What GitHub reported |
| --- | --- |
| Attempt 1 deployment log | The lookup found zero artifacts. |
| Attempt 2 deployment log | The lookup found two `github-pages` artifacts. |
| Saved run metadata | `run_attempt` was `2` when the metadata was captured. |
| Saved artifact inventory | Artifact IDs `15311197664` and `15310363990` both had the name `github-pages` and both were unexpired. |

Replay the saved inventory from the repository root.

```sh
gh artifact-doctor --fixture examples/rational-route --expect github-pages
```

The replay reports `duplicates`. The artifact API lists records for the run as a whole, so the reported run attempt and each artifact’s producer attempt are separate facts. GitHub recorded different archive digests for these artifacts. Those digests describe the uploaded archives, whose packaging metadata can differ even if the files inside are identical.

Use the artifact IDs and timestamps to locate the relevant upload and deploy logs. Before retrying, check that the upload job succeeded, the deploy job depends on it, and the workflow produces one artifact with the expected name. If the run already contains duplicates, consider a fresh workflow run after resolving the upload issue.

The [example files](../examples/rational-route) preserve public metadata from the run. Live results may change as GitHub expires or removes artifacts. [GitHub artifact API reference](https://docs.github.com/en/rest/actions/artifacts#list-workflow-run-artifacts)
