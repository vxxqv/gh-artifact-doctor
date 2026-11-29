# Compare two workflow runs

Use `--baseline-run` when you have a reference run and want to see whether the candidate still provides the same expected artifacts. Pick comparable runs from the same workflow where possible. Use the artifact names configured in the consuming step.

```sh
gh artifact-doctor https://github.com/OWNER/REPO/actions/runs/CANDIDATE_ID \
  --baseline-run https://github.com/OWNER/REPO/actions/runs/BASELINE_ID \
  --expect github-pages
```

The command checks the same names in both inventories and reports both statuses and matching evidence. Use `--shards blob-report:4` to check the report from each of four Playwright test shards. Add `--format markdown` for a job summary or `--format json` for automation.

In the saved Rational Route example, the baseline held one active `github-pages` artifact, ID `15308774751`. The failed deployment listed two active copies, IDs `15310363990` and `15311197664`. The comparison reads `available` on the baseline and `duplicates` on the candidate. [Baseline run](https://github.com/vxxqv/rational-route/actions/runs/46259287712) · [Candidate run](https://github.com/vxxqv/rational-route/actions/runs/46263619891) · [Browser replay](https://vxxqv.github.io/gh-artifact-doctor/)

## Use the result in CI

The candidate determines the exit status. If every expected candidate artifact is available, the command exits `0`. If a candidate artifact is missing, expired, or duplicated, it exits `1`. If the command cannot verify either inventory, it exits `2`. Use a completed baseline for a consistent reference. An in-progress run produces provisional results, and GitHub can expire artifacts after the run ends.

With `--format json`, `run`, `inventory`, and `checks` at the top level describe the candidate. `baseline` contains the same report fields for the reference run. Match each run's checks by `name` and read `run.final` for each before treating the result as settled. Both live run URLs must be accessible to the authenticated GitHub CLI account.

The comparison uses metadata from each run. Use workflow logs if you need to determine which job or retry produced a file. Use a separate file comparison if you need to verify archive contents.
