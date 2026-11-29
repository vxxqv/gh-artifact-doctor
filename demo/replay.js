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
    runId: "Fixture / playwright-shards",
    attempt: 1,
    expected: "blob-report-3",
    context: "The merge job expects a blob report from each of four test shards. This example checks the exact artifact name for shard 3.",
    artifacts: [
      { id: "101", name: "blob-report-1", expired: false },
      { id: "102", name: "blob-report-2", expired: false },
      { id: "104", name: "blob-report-4", expired: false },
    ],
    recovery: "Open the shard 3 job and confirm that its upload step ran and used the expected name. Verify the complete shard set before merging reports.",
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

function initReplay(document, navigator) {
  const id = (name) => document.getElementById(name);
  const text = (name, value) => { id(name).textContent = value; };
  const labels = {
    duplicates: "Duplicate matches",
    missing: "Missing artifact",
    expired: "Expired artifact",
    available: "Artifact available",
  };
  let selected = snapshots.pages;
  let command = "";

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

  function clearCopyFeedback() {
    text("copy-status", "");
    id("copy-fallback").hidden = true;
    id("copy-fallback").value = "";
  }

  function showRun(snapshot) {
    selected = snapshot;
    text("source-type", snapshot.source);
    text("run-heading", snapshot.title);
    text("run-id", snapshot.runId);
    text("run-attempt", snapshot.attempt);
    text("expected-name", snapshot.expected);
    text("run-context", snapshot.context);
    setLink("run-link", snapshot.runUrl ? { url: snapshot.runUrl } : null);
    id("outcome").hidden = true;
    command = "";
    clearCopyFeedback();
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
    if (artifact.created) addField(fields, "Created (UTC)", artifact.created);
    if (artifact.digest) addField(fields, "Archive digest", artifact.digest, "digest");
    row.append(fields);
    return row;
  }

  function runCheck() {
    const { status, matches, active, expired } = diagnose(selected.artifacts, selected.expected);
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
    id("evidence-list").replaceChildren(...matches.map(evidenceRow));
    id("empty-evidence").hidden = matches.length > 0;
    const others = status === "missing" ? selected.artifacts.map((item) => item.name + " (ID " + item.id + ")") : [];
    text("other-evidence", others.length ? "Other records in this snapshot include " + others.join(", ") + "." : "");
    id("other-evidence").hidden = others.length === 0;
    const showDigest = matches.some((artifact) => artifact.digest);
    id("digest-note").hidden = !showDigest;
    id("evidence-guide").open = showDigest;
    text("recovery", selected.recovery);
    setLink("recovery-link", selected.recoveryLink);
    command = selected.runUrl ? "gh artifact-doctor " + selected.runUrl + " --expect " + selected.expected : "";
    text("command-text", command);
    id("command-block").hidden = !command;
    clearCopyFeedback();
    id("outcome").hidden = false;
    id("outcome-title").focus();
  }

  document.querySelectorAll('input[name="snapshot"]').forEach((input) => {
    input.addEventListener("change", () => showRun(snapshots[input.value]));
  });
  id("run-check").addEventListener("click", runCheck);
  id("copy-command").addEventListener("click", async () => {
    const capturedCommand = command;
    if (!capturedCommand) return;
    clearCopyFeedback();
    try {
      await navigator.clipboard.writeText(capturedCommand);
      if (command === capturedCommand) text("copy-status", "Command copied.");
    } catch {
      if (command !== capturedCommand) return;
      const fallback = id("copy-fallback");
      fallback.value = capturedCommand;
      fallback.hidden = false;
      fallback.focus();
      fallback.select();
      text("copy-status", "Copy the selected command with your keyboard.");
    }
  });
  const initial = document.querySelector('input[name="snapshot"]:checked');
  showRun(snapshots[initial.value]);
}

if (typeof module === "object" && module.exports) module.exports = { snapshots, diagnose };
if (typeof document !== "undefined") initReplay(document, navigator);
