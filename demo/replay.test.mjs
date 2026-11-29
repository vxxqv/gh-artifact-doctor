import assert from "node:assert/strict";
import test from "node:test";
import replay from "./replay.js";

const { snapshots, diagnose, diagnoseShards, baselineEvidence, diagnosisCommand, markdownSummary } = replay;

for (const [key, status, active, expired] of [
  ["pages", "duplicates", 2, 0],
  ["report", "expired", 0, 1],
  ["handoff", "available", 1, 0],
]) {
  test(key + " reports " + status + " from its saved records", () => {
    const { artifacts, expected } = snapshots[key];
    const result = diagnose(artifacts, expected);
    assert.deepEqual([result.status, result.active, result.expired], [status, active, expired]);
  });
}

test("Playwright replay includes every expected shard and exact evidence", () => {
  const { artifacts, shards } = snapshots.shard;
  const result = diagnoseShards(artifacts, shards);
  assert.deepEqual(
    result.map((item) => [item.index, item.name, item.status, item.matches.map(({ id }) => id)]),
    [
      [1, "blob-report-1", "available", ["101"]],
      [2, "blob-report-2", "available", ["102"]],
      [3, "blob-report-3", "missing", []],
      [4, "blob-report-4", "available", ["104"]],
    ],
  );
});

test("the public replay preserves the run and both artifact IDs", () => {
  const { runId, attempt, artifacts, expected } = snapshots.pages;
  assert.equal(runId, "46263619891");
  assert.equal(attempt, 2);
  assert.deepEqual(diagnose(artifacts, expected).matches.map((item) => item.id), ["15311197664", "15310363990"]);
});

test("partial names do not match exact artifact names", () => {
  assert.equal(diagnose(snapshots.pages.artifacts, "github").status, "missing");
});

test("the public baseline has one exact match before the candidate has duplicates", () => {
  const baseline = baselineEvidence(snapshots.pages);
  assert.deepEqual([baseline.status, baseline.active, baseline.expired], ["available", 1, 0]);
  assert.equal(baseline.run.runId, "46259287712");
  assert.equal(baseline.run.attempt, 1);
  assert.equal(baseline.run.conclusion, "success");
  assert.deepEqual(baseline.matches, [{
    id: "15308774751",
    name: "github-pages",
    expired: false,
    created: "2026-11-29T11:51:53Z",
    digest: "sha256:157b7e0d2485047acc51024c7e1ce956907b0bc8c957dcf2346726f25f77dbf4",
  }]);
  assert.equal(diagnose(snapshots.pages.artifacts, snapshots.pages.expected).status, "duplicates");
  for (const key of ["shard", "report", "handoff"]) {
    assert.equal(baselineEvidence(snapshots[key]), null);
  }
});

test("the copied command includes the baseline only for a two-run replay", () => {
  const snapshot = snapshots.pages;
  const original = "gh artifact-doctor https://github.com/vxxqv/rational-route/actions/runs/46263619891 --expect github-pages";
  assert.equal(diagnosisCommand(snapshot), original);
  assert.equal(
    diagnosisCommand(snapshot, baselineEvidence(snapshot)),
    original + " --baseline-run https://github.com/vxxqv/rational-route/actions/runs/46259287712",
  );
  assert.equal(diagnosisCommand(snapshots.shard), "");
});

test("public job summary links the run and includes both duplicate IDs", () => {
  const snapshot = snapshots.pages;
  const match = { name: snapshot.expected, ...diagnose(snapshot.artifacts, snapshot.expected) };
  const markdown = markdownSummary(snapshot, [match]);
  assert.ok(markdown.startsWith("### Artifact Doctor\n\n"));
  assert.ok(markdown.includes("Public snapshot · Rational Route"));
  assert.ok(markdown.includes("[46263619891](" + snapshot.runUrl + ") · captured attempt 2"));
  assert.ok(markdown.includes("**Outcome:** duplicates"));
  assert.ok(markdown.includes("| github-pages | duplicates | 2 | 0 | 15311197664, 15310363990 |"));
  assert.ok(markdown.includes("Identifying which attempt produced each artifact requires separate evidence."));
  assert.ok(!markdown.includes("Baseline run"));
});

test("the comparison summary includes both linked runs, the transition and all artifact IDs", () => {
  const snapshot = snapshots.pages;
  const match = { name: snapshot.expected, ...diagnose(snapshot.artifacts, snapshot.expected) };
  const baseline = baselineEvidence(snapshot);
  const markdown = markdownSummary(snapshot, [match], baseline);
  assert.ok(markdown.includes("**Baseline run:** [46259287712](" + baseline.run.runUrl + ") · captured attempt 1"));
  assert.ok(markdown.includes("**Workflow run:** [46263619891](" + snapshot.runUrl + ") · captured attempt 2"));
  assert.ok(markdown.includes("**Status change:** available → duplicates"));
  assert.ok(markdown.includes("**Baseline evidence:** 1 active, 0 expired · artifact IDs 15308774751"));
  assert.ok(markdown.includes("| github-pages | duplicates | 2 | 0 | 15311197664, 15310363990 |"));
});

test("synthetic job summary lists all four shards, including missing evidence", () => {
  const snapshot = snapshots.shard;
  const markdown = markdownSummary(snapshot, diagnoseShards(snapshot.artifacts, snapshot.shards));
  assert.ok(markdown.includes("**Source:** Synthetic example · Playwright report merge"));
  assert.ok(markdown.includes("**Workflow run:** 9004 · captured attempt 1"));
  assert.ok(markdown.includes("Incomplete shard set (3 of 4 available)"));
  assert.deepEqual(
    markdown.split("\n").filter((line) => line.startsWith("| blob-report")),
    [
      "| blob-report-1 | available | 1 | 0 | 101 |",
      "| blob-report-2 | available | 1 | 0 | 102 |",
      "| blob-report-3 | missing | 0 | 0 | — |",
      "| blob-report-4 | available | 1 | 0 | 104 |",
    ],
  );
  assert.ok(!markdown.includes("https://github.com/"));
});

test("job summary keeps incoming text inside its paragraph or table cell", () => {
  const snapshot = { ...snapshots.report, runUrl: "https://unexpected.example/run" };
  const name = "tag|[*]<x>\nnext";
  const match = { name, status: "expired", active: 0, expired: 1, matches: [{ id: "1|[x]" }] };
  const markdown = markdownSummary(snapshot, [match]);
  const escapedRow = String.raw`| tag\|\[\*\]&lt;x&gt; next | expired | 0 | 1 | 1\|\[x\] |`;
  assert.ok(markdown.includes(escapedRow));
  assert.ok(markdown.includes("**Outcome:** expired"));
  assert.ok(!markdown.includes(snapshot.runUrl));
});
