# Rational Route deployment fixture

The saved metadata is from the public Rational Route Pages deployment. The run reports attempt 2. Its artifact inventory contains two active records named `github-pages` with different IDs. The run view identifies an attempt and the artifact list covers the run as a whole.

From the repository root, replay the capture with the extension.

```sh
gh artifact-doctor --fixture examples/rational-route --expect github-pages
```

The expected exit status is `1` for a finding. Both records were active when captured. GitHub may subsequently expire or remove the live artifacts. [Public workflow run](https://github.com/vxxqv/rational-route/actions/runs/46263619891)
