"use strict";

const snapshots = {
  pages: {
    title: "Rational Route Pages deployment",
    source: "Public snapshot",
    runId: "46263619891",
    runUrl: "https://github.com/vxxqv/rational-route/actions/runs/46263619891",
    attempt: 2,
    expected: "github-pages",
    context: "The deploy job was retried after its upload step had already run. This snapshot shows the workflow’s artifact listing after the retry.",
    baseline: {
      runId: "46259287712",
      runUrl: "https://github.com/vxxqv/rational-route/actions/runs/46259287712",
      attempt: 1,
      conclusion: "success",
      artifacts: [{
        id: "15308774751", name: "github-pages", expired: false,
        created: "2026-11-29T11:51:53Z",
        digest: "sha256:157b7e0d2485047acc51024c7e1ce956907b0bc8c957dcf2346726f25f77dbf4",
      }],
    },
    artifacts: [
      {
        id: "15311197664", name: "github-pages", expired: false,
        created: "2026-11-29T12:43:39Z",
        digest: "sha256:596268975bc8c7c3a936aa0d4bb2264ea5c762558590f9f20bdf570d18a95fe4",
      },
      {
        id: "15310363990", name: "github-pages", expired: false,
        created: "2026-11-29T12:42:24Z",
        digest: "sha256:e49df65995e87fff86aa824818b1fb8a26afa81121e31a65b2f0cbad1a53d882",
      },
    ],
    recovery: "Trigger a fresh workflow run at the intended revision. Rational Route also updated its workflow to use the same attempt-specific name for upload and deployment. The follow-up run published successfully.",
    recoveryLink: {
      title: "See the successful follow-up",
      url: "https://github.com/vxxqv/rational-route/actions/runs/46264234871",
    },
  },
  shard: {
    title: "Playwright report merge",
    source: "Synthetic example",
    runId: "9004",
    attempt: 1,
    shards: { prefix: "blob-report", count: 4 },
    context: "The merge job needs one blob report from each of four test shards. The check looks for all four exact names in this run's saved artifact listing.",
    artifacts: [
      { id: "101", name: "blob-report-1", expired: false },
      { id: "102", name: "blob-report-2", expired: false },
      { id: "104", name: "blob-report-4", expired: false },
    ],
    recovery: "Check whether shard 3 uploaded under the expected name. Rerun that job if GitHub offers the option, or start a fresh run after fixing the upload. Confirm all four reports before merging.",
    recoveryLink: {
      title: "Playwright’s report merge example",
      url: "https://playwright.dev/docs/test-sharding#github-actions-example",
    },
  },
  report: {
    title: "Archived test report",
    source: "Synthetic example",
    runId: "Fixture / expired-report",
    attempt: 1,
    expected: "smoke-test-report",
    context: "A release engineer is retrieving a report from an earlier test run. The captured listing includes its retention status.",
    artifacts: [{ id: "201", name: "smoke-test-report", expired: true }],
    recovery: "Run the producer workflow on the revision you want to verify. Set retention to cover the period when reviewers need the report.",
    recoveryLink: {
      title: "Manage GitHub artifact retention",
      url: "https://docs.github.com/en/actions/how-tos/manage-workflow-runs/remove-workflow-artifacts",
    },
  },
  handoff: {
    title: "Build-to-publish handoff",
    source: "Synthetic example",
    runId: "Fixture / build-handoff",
    attempt: 1,
    expected: "site-bundle",
    context: "The publish job needs the artifact named site-bundle from the build in its workflow run.",
    artifacts: [{ id: "301", name: "site-bundle", expired: false }],
    recovery: "Use the matching artifact ID to retrieve this exact record. Confirm its producer and contents before publishing.",
    recoveryLink: {
      title: "Download an artifact by ID",
      url: "https://docs.github.com/en/rest/actions/artifacts#download-an-artifact",
    },
  },
};

function diagnose(artifacts, expected) {
  const matches = artifacts.filter((artifact) => artifact.name === expected);
  const active = matches.filter((artifact) => !artifact.expired).length;
  const expired = matches.length - active;
  let status = "missing";
  if (active > 1) status = "duplicates";
  else if (active === 1) status = "available";
  else if (expired) status = "expired";
  return { status, matches, active, expired };
}

function diagnoseShards(artifacts, { prefix, count }) {
  return Array.from({ length: count }, (_, offset) => {
    const index = offset + 1;
    const name = prefix + "-" + index;
    return { index, name, ...diagnose(artifacts, name) };
  });
}

function baselineEvidence(snapshot) {
  const run = snapshot.baseline;
  if (!run) return null;
  return { run, ...diagnose(run.artifacts, snapshot.expected) };
}

function matchIds(result) {
  return result.matches.map((artifact) => artifact.id).join(", ") || "—";
}

function diagnosisCommand(snapshot, baseline) {
  if (!snapshot.runUrl) return "";
  const command = "gh artifact-doctor " + snapshot.runUrl + " --expect " + snapshot.expected;
  return baseline ? command + " --baseline-run " + baseline.run.runUrl : command;
}

function markdownText(value) {
  return String(value)
    .replace(/[\r\n]+/g, " ")
    .replace(/[&<>]/g, (character) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;" })[character])
    .replace(/[\\\x60*_~|[\]]/g, "\\$&");
}

function markdownRunLink({ runId, runUrl }) {
  const label = markdownText(runId);
  const safeRunLink = /^https:\/\/github\.com\/[\w.-]+\/[\w.-]+\/actions\/runs\/\d+$/.test(runUrl);
  return safeRunLink ? "[" + label + "](" + runUrl + ")" : label;
}

function statusTransition(baseline, candidate) {
  return baseline.status + " → " + candidate.status;
}

function markdownSummary(snapshot, summaries, baseline) {
  const available = summaries.filter((row) => row.status === "available").length;
  let outcome = summaries[0].status;
  if (snapshot.shards) {
    const label = available === summaries.length ? "All shards present" : "Incomplete shard set";
    outcome = label + " (" + available + " of " + summaries.length + " available)";
  }
  const comparison = baseline ? [
    "**Baseline run:** " + markdownRunLink(baseline.run) + " · captured attempt " + markdownText(baseline.run.attempt),
    "",
    "**Status change:** " + markdownText(statusTransition(baseline, summaries[0])),
    "",
    "**Baseline evidence:** " + markdownText(baseline.active) + " active, " + markdownText(baseline.expired) +
      " expired · artifact IDs " + markdownText(matchIds(baseline)),
    "",
  ] : [];
  const rows = summaries.map((row) => {
    const columns = [row.name, row.status, row.active, row.expired, matchIds(row)];
    return "| " + columns.map(markdownText).join(" | ") + " |";
  });
  return [
    "### Artifact Doctor",
    "",
    "**Source:** " + markdownText(snapshot.source) + " · " + markdownText(snapshot.title),
    "",
    "**Workflow run:** " + markdownRunLink(snapshot) + " · captured attempt " + markdownText(snapshot.attempt),
    "",
    ...comparison,
    "**Outcome:** " + markdownText(outcome),
    "",
    "| Expected artifact | Status | Active | Expired | Artifact IDs |",
    "| --- | --- | ---: | ---: | --- |",
    ...rows,
    "",
    "The artifact listing is scoped to the run. Identifying which attempt produced each artifact requires separate evidence.",
    "",
  ].join("\n");
}

function initReplay(document, navigator) {
  const id = (name) => document.getElementById(name);
  const text = (name, value) => { id(name).textContent = value; };
  const labels = {
    duplicates: "Duplicate matches",
    missing: "Missing artifact",
    expired: "Expired artifact",
    available: "Artifact available",
  };
  const shardLabels = { duplicates: "Duplicate", missing: "Missing", expired: "Expired", available: "Present" };
  const commandClipboard = {
    status: "copy-status",
    fallback: "copy-fallback",
    done: "Command copied.",
    manual: "Copy the selected command with your keyboard.",
  };
  const summaryClipboard = {
    status: "summary-copy-status",
    fallback: "summary-copy-fallback",
    done: "Markdown summary copied.",
    manual: "Copy the selected Markdown with your keyboard.",
  };
  let selected = snapshots.pages;
  let command = "";
  let summaryMarkdown = "";
  let viewRevision = 0;

  function setLink(name, link) {
    const anchor = id(name);
    if (link) {
      anchor.href = link.url;
      if (link.title) anchor.textContent = link.title;
    } else {
      anchor.removeAttribute("href");
    }
    anchor.hidden = !link;
  }

  function clearCopyFeedback({ status, fallback }) {
    text(status, "");
    id(fallback).hidden = true;
    id(fallback).value = "";
  }

  function resetOutput() {
    viewRevision += 1;
    clearCopyFeedback(commandClipboard);
    clearCopyFeedback(summaryClipboard);
    id("summary-preview").open = false;
    id("baseline-evidence").open = false;
  }

  async function copy(value, feedback) {
    if (!value) return;
    const revision = viewRevision;
    clearCopyFeedback(feedback);
    try {
      await navigator.clipboard.writeText(value);
      if (revision === viewRevision) text(feedback.status, feedback.done);
    } catch {
      if (revision !== viewRevision) return;
      const fallback = id(feedback.fallback);
      fallback.value = value;
      fallback.hidden = false;
      fallback.focus();
      fallback.select();
      text(feedback.status, feedback.manual);
    }
  }

  function showRun(snapshot) {
    selected = snapshot;
    text("source-type", snapshot.source);
    text("run-heading", snapshot.title);
    text("run-id", snapshot.runId);
    text("run-attempt", snapshot.attempt);
    text("expected-label", snapshot.shards ? "Expected artifacts" : "Expected artifact");
    text("expected-name", snapshot.shards
      ? snapshot.shards.prefix + "-1 through " + snapshot.shards.prefix + "-" + snapshot.shards.count
      : snapshot.expected);
    text("run-context", snapshot.context);
    setLink("run-link", snapshot.runUrl ? { url: snapshot.runUrl } : null);
    id("compare-runs").hidden = !snapshot.baseline;
    id("run-comparison").hidden = true;
    id("outcome").hidden = true;
    command = "";
    summaryMarkdown = "";
    text("summary-text", "");
    resetOutput();
  }

  function addField(list, label, value, className) {
    const group = document.createElement("div");
    const term = document.createElement("dt");
    const description = document.createElement("dd");
    if (className) group.className = className;
    term.textContent = label;
    description.textContent = value;
    group.append(term, description);
    list.append(group);
  }

  function evidenceRow(artifact) {
    const row = document.createElement("li");
    const fields = document.createElement("dl");
    row.className = "evidence-row";
    fields.className = "artifact-info";
    addField(fields, "Artifact ID", artifact.id);
    addField(fields, "Retention status", artifact.expired ? "Expired" : "Active");
    if (artifact.created) addField(fields, "Created (UTC)", artifact.created, "created");
    if (artifact.digest) addField(fields, "Archive digest", artifact.digest, "digest");
    row.append(fields);
    return row;
  }

  function showArtifactReport({ status, matches, active, expired }) {
    const explanations = {
      duplicates: active + " nonexpired artifacts match " + selected.expected + " exactly.",
      missing: "No record named " + selected.expected + " appears in this snapshot.",
      expired: "Matching records exist for " + selected.expected + ", and all are expired.",
      available: "One nonexpired artifact matches " + selected.expected + " exactly.",
    };
    text("outcome-title", labels[status]);
    text("outcome-summary", explanations[status]);
    text("active-count", active);
    text("expired-count", expired);
    text("evidence-heading", "Matching evidence");
    id("evidence-list").replaceChildren(...matches.map(evidenceRow));
    id("empty-evidence").hidden = matches.length > 0;
    return matches;
  }

  function showComparison(baseline, candidate) {
    id("run-comparison").hidden = !baseline;
    if (!baseline) return;
    const transition = statusTransition(baseline, candidate);
    text("comparison-heading", transition[0].toUpperCase() + transition.slice(1));
    setLink("baseline-run-link", { url: baseline.run.runUrl, title: "Open run " + baseline.run.runId });
    setLink("candidate-run-link", { url: selected.runUrl, title: "Open run " + selected.runId });
    text("baseline-run-meta", "Captured attempt " + baseline.run.attempt + " · " + baseline.run.conclusion +
      " · " + baseline.active + " active");
    text("candidate-run-meta", "Captured attempt " + selected.attempt + " · " + candidate.active + " active");
    text("baseline-artifact-ids", matchIds(baseline));
    id("baseline-evidence-list").replaceChildren(...baseline.matches.map(evidenceRow));
  }

  function showShardReport(shards) {
    const present = shards.filter((shard) => shard.status === "available").length;
    text("outcome-title", present === shards.length ? "All shards present" : "Incomplete shard set");
    text("outcome-summary", present + " of " + shards.length + " expected reports have one active match.");
    text("active-count", shards.reduce((sum, shard) => sum + shard.active, 0));
    text("expired-count", shards.reduce((sum, shard) => sum + shard.expired, 0));
    text("evidence-heading", "Shard evidence");
    id("empty-evidence").hidden = true;
    id("evidence-list").replaceChildren(...shards.map((shard) => {
      const row = document.createElement("li");
      const fields = document.createElement("dl");
      row.className = shard.status === "available" ? "evidence-row" : "evidence-row shard-gap";
      fields.className = "artifact-info shard-info";
      addField(fields, "Shard", shard.index);
      addField(fields, "Expected artifact", shard.name);
      addField(fields, "Status", shardLabels[shard.status]);
      addField(fields, "Evidence IDs", matchIds(shard));
      row.append(fields);
      return row;
    }));
    return shards.flatMap((shard) => shard.matches);
  }

  function runCheck(compareBaseline) {
    resetOutput();
    const summaries = selected.shards
      ? diagnoseShards(selected.artifacts, selected.shards)
      : [{ name: selected.expected, ...diagnose(selected.artifacts, selected.expected) }];
    const matches = selected.shards ? showShardReport(summaries) : showArtifactReport(summaries[0]);
    const baseline = compareBaseline ? baselineEvidence(selected) : null;
    text("result-label", baseline ? "Candidate diagnosis" : "Diagnosis");
    showComparison(baseline, summaries[0]);
    const showDigest = matches.some((artifact) => artifact.digest);
    id("digest-note").hidden = !showDigest;
    id("evidence-guide").open = Boolean(selected.shards) || showDigest;
    text("recovery", selected.recovery);
    setLink("recovery-link", selected.recoveryLink);
    command = diagnosisCommand(selected, baseline);
    text("command-heading", baseline ? "Compare these runs with the CLI" : "Check this run with the CLI");
    text("command-text", command);
    id("command-block").hidden = !command;
    summaryMarkdown = markdownSummary(selected, summaries, baseline);
    text("summary-text", summaryMarkdown);
    id("outcome").hidden = false;
    id(baseline ? "comparison-heading" : "outcome-title").focus();
  }

  document.querySelectorAll('input[name="snapshot"]').forEach((input) => {
    input.addEventListener("change", () => showRun(snapshots[input.value]));
  });
  id("run-check").addEventListener("click", () => runCheck(false));
  id("compare-runs").addEventListener("click", () => runCheck(true));
  id("copy-command").addEventListener("click", () => copy(command, commandClipboard));
  id("copy-summary").addEventListener("click", () => copy(summaryMarkdown, summaryClipboard));
  const requested = new URLSearchParams(document.location.search).get("case");
  const initial = Object.hasOwn(snapshots, requested) ? requested : "pages";
  document.querySelector('input[name="snapshot"][value="' + initial + '"]').checked = true;
  showRun(snapshots[initial]);
}

if (typeof module === "object" && module.exports) {
  module.exports = { snapshots, diagnose, diagnoseShards, baselineEvidence, diagnosisCommand, markdownSummary };
}
if (typeof document !== "undefined") initReplay(document, navigator);
