# Check Playwright reports before merging

The [Playwright GitHub Actions example](https://playwright.dev/docs/test-sharding#github-actions-example) uploads `blob-report-1` through `blob-report-4`. Finding artifacts that match `blob-report-*` only tells you what can be downloaded. To detect gaps, compare the run’s inventory with the four names the merge job expects.

```sh
gh artifact-doctor https://github.com/OWNER/REPO/actions/runs/RUN_ID --shards blob-report:4
```

Use the prefix and shard count from your own upload configuration. Each group accepts 1–100 shards. If a report is missing, check the corresponding job’s upload step and artifact name. Rerun the affected job if GitHub offers that option, or start a fresh run after fixing the upload. Check the complete set again before merging.

## Use it in GitHub Actions

Keep the merge job’s `needs` dependency on every shard producer. Add `actions: read` under the merge job’s `permissions`, keeping `contents: read` for checkout and any other permissions its existing steps need.

```yaml
permissions:
  actions: read
  contents: read
```

For a workflow on GitHub.com, add this step to the merge job before `actions/download-artifact`. It uses the job’s GitHub token to inspect the current run and puts the diagnosis on the run’s Summary tab. [GitHub Actions job summaries](https://docs.github.com/en/actions/reference/workflows-and-actions/workflow-commands#adding-a-job-summary)

```yaml
- name: Verify Playwright shard reports
  shell: bash
  env:
    GH_TOKEN: ${{ github.token }}
    RUN_URL: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
  run: |
    gh extension install vxxqv/gh-artifact-doctor --pin v0.3.0
    gh artifact-doctor "$RUN_URL" --shards blob-report:4 --format markdown >> "$GITHUB_STEP_SUMMARY"
```

The step still fails with exit `1` if a shard report is missing, expired, or duplicated. The Markdown diagnosis appears on the Summary tab even when this check fails. Exit `2` means Artifact Doctor could not complete the diagnosis, so look for the error in the step log. With the download step’s default success condition, either failure stops the merge from downloading reports.

Artifact Doctor checks the metadata GitHub lists for the workflow run. Confirm which jobs produced the reports if you need evidence for a particular retry attempt.

## Try the example offline

From this repository’s root, run the command below against the synthetic fixture. It checks four names and exits `1` because `blob-report-3` is absent.

```sh
gh artifact-doctor --fixture examples/playwright-shards --shards blob-report:4 --format json
```

[Open the same fixture in the browser](https://vxxqv.github.io/gh-artifact-doctor/?case=shard).
