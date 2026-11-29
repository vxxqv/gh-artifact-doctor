# One Pages run, two artifact failures

Rational Route’s Pages deployment failed with an empty artifact lookup. The retry failed again, this time because the deploy action found two artifacts named `github-pages`. Both log messages came from the same [GitHub Actions run, `46263619891`](https://github.com/vxxqv/rational-route/actions/runs/46263619891).

| Evidence | What GitHub reported |
| --- | --- |
| Attempt 1 deployment log | The lookup found zero artifacts. |
| Attempt 2 deployment log | The lookup found two `github-pages` artifacts. |
| Saved run metadata | `run_attempt` was `2` when the metadata was captured. |
| Saved artifact inventory | Artifact IDs `15311197664` and `15310363990` both had the name `github-pages` and both were unexpired. |

## Replay the capture

Open the saved run in your browser or reproduce the diagnosis with the standalone v0.4.0 executable. After downloading the files, replay runs locally without GitHub CLI or sign-in. [Browser replay](https://vxxqv.github.io/gh-artifact-doctor/)

1. Save the [Windows x64 executable](https://github.com/vxxqv/gh-artifact-doctor/releases/download/v0.4.0/gh-artifact-doctor-windows-amd64.exe) or the [Linux x86-64 executable](https://github.com/vxxqv/gh-artifact-doctor/releases/download/v0.4.0/gh-artifact-doctor-linux-amd64) in an empty folder. For macOS and Arm builds, the release includes matching executables and their checksums. [v0.4.0 release files](https://github.com/vxxqv/gh-artifact-doctor/releases/tag/v0.4.0) · [Published SHA256SUMS](https://github.com/vxxqv/gh-artifact-doctor/releases/download/v0.4.0/SHA256SUMS)
2. In that folder, create a subfolder named `rational-route`. Save the two files below inside it under their existing names. [run.json](https://raw.githubusercontent.com/vxxqv/gh-artifact-doctor/c338411e728d78afd1842e4bb81f970fe2409904/examples/rational-route/run.json) · [artifacts.json](https://raw.githubusercontent.com/vxxqv/gh-artifact-doctor/c338411e728d78afd1842e4bb81f970fe2409904/examples/rational-route/artifacts.json)

Open a terminal in the folder containing the executable.

### Windows x64 PowerShell

```powershell
$asset = '.\gh-artifact-doctor-windows-amd64.exe'
$expected = '250d85895a880f11c75e3cd42c6d2e1280cb3b929c4eb591f8ad524d3a8d7c36'
if ((Get-FileHash -LiteralPath $asset -Algorithm SHA256).Hash -ne $expected) {
    throw 'The executable does not match the published SHA-256.'
}
& $asset --fixture rational-route --expect github-pages
```

### Linux x86-64 shell

```sh
asset=gh-artifact-doctor-linux-amd64
expected=a746ed08c1de6b06f4f64c7b1cb6de5a97a9affeb80f08e6107e2b1890ae58e6
printf '%s  %s\n' "$expected" "$asset" | sha256sum --check --strict - &&
  chmod +x "$asset" &&
  "./$asset" --fixture rational-route --expect github-pages
```

The command reports `duplicates "github-pages" (2 active, 0 expired)` with IDs `15310363990` and `15311197664`. Exit `1` means it found the expected artifact issue. The result reflects the saved inventory and stays the same after the live artifacts expire.

## Interpret the evidence

The artifact API lists records for the run as a whole, so the reported run attempt and each artifact’s producer attempt are separate facts. GitHub recorded different archive digests for these artifacts. Those digests describe the uploaded archives, whose packaging metadata can differ even if the files inside are identical.

Use the artifact IDs and timestamps to locate the relevant upload and deploy logs. Before retrying, check that the upload job succeeded, the deploy job depends on it, and the workflow produces one artifact with the expected name. If the run already contains duplicates, consider a fresh workflow run after resolving the upload issue.

The [example files](../examples/rational-route) preserve public metadata from the run. Live results may change as GitHub expires or removes artifacts. [GitHub artifact API reference](https://docs.github.com/en/rest/actions/artifacts#list-workflow-run-artifacts)
