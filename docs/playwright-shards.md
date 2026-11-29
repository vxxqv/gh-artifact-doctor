# Check Playwright reports before merging

The [Playwright GitHub Actions example](https://playwright.dev/docs/test-sharding#github-actions-example) uploads `blob-report-1` through `blob-report-4`. Finding artifacts that match `blob-report-*` only tells you what can be downloaded. To detect gaps, compare the run’s inventory with the four names the merge job expects.

```sh
gh artifact-doctor https://github.com/OWNER/REPO/actions/runs/RUN_ID --shards blob-report:4
```

Use the prefix and shard count from your own upload configuration. Each group accepts 1–100 shards. If a report is missing, check the corresponding job’s upload step and artifact name. Rerun the affected job if GitHub offers that option, or start a fresh run after fixing the upload. Check the complete set again before merging.

## Use it in GitHub Actions

In a GitHub-hosted workflow, put this step in the report merge job after the shard jobs have finished and before `actions/download-artifact`. Give that job’s token `actions: read` alongside any permissions its existing steps need. The check exits `1` if any report is missing, expired, or duplicated and `2` if it cannot read a complete inventory. While a run is in progress, more artifacts can still appear, so make the merge job depend on every report producer.

```yaml
- name: Verify Playwright shard reports
  env:
    GH_TOKEN: ${{ github.token }}
    RUN_URL: ${{ github.server_url }}/${{ github.repository }}/actions/runs/${{ github.run_id }}
  run: |
    gh extension install vxxqv/gh-artifact-doctor --pin v0.2.0
    gh artifact-doctor "$RUN_URL" --shards blob-report:4
```

Artifact Doctor checks the metadata GitHub lists for the workflow run. Confirm which jobs produced the reports if you need evidence for a particular retry attempt.

## Try the example offline

From this repository’s root, run the command below against the synthetic fixture. It checks four names and exits `1` because `blob-report-3` is absent.

```sh
gh artifact-doctor --fixture examples/playwright-shards --shards blob-report:4 --format json
```

[Open the same fixture in the browser](https://vxxqv.github.io/gh-artifact-doctor/?case=shard).
