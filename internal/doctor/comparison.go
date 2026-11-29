package doctor

import (
	"fmt"
	"io"
	"strings"
)

type comparisonReport struct {
	report
	Baseline report `json:"baseline"`
}

func writeComparisonRun(output *strings.Builder, label string, run runSummary, markdown bool) {
	if markdown {
		fmt.Fprintf(output, "**%s** · ", label)
		writeMarkdownRun(output, run, false)
	} else {
		fmt.Fprintf(output, "%s · %s · run %d · Status: %q", label, run.Repository, run.ID, run.Status)
		if run.Conclusion != nil {
			fmt.Fprintf(output, " (%q)", *run.Conclusion)
		}
		fmt.Fprintf(output, " · Reported attempt: %d", run.ReportedAttempt)
	}
	if !run.Final {
		output.WriteString(" · Findings are provisional until this run completes.")
	}
	output.WriteString("\n\n")
}

func renderComparison(w io.Writer, baseline, candidate report, markdown bool) error {
	var output strings.Builder
	if markdown {
		output.WriteString("### Artifact Doctor\n\n")
	} else {
		output.WriteString("Artifact Doctor · Run comparison\n\n")
	}
	writeComparisonRun(&output, "Baseline", baseline.Run, markdown)
	writeComparisonRun(&output, "Candidate", candidate.Run, markdown)

	if markdown {
		output.WriteString("| Expected artifact | Baseline status | Candidate status | Baseline active / expired | Candidate active / expired | Baseline evidence IDs | Candidate evidence IDs |\n")
		output.WriteString("| --- | --- | --- | ---: | ---: | --- | --- |\n")
	}
	// Both inspections use the same ordered expectations.
	for i, current := range candidate.Checks {
		reference := baseline.Checks[i]
		if markdown {
			fmt.Fprintf(&output, "| %s | %s | %s | %d / %d | %d / %d | %s | %s |\n",
				escapeMarkdown(current.Name), reference.Status, current.Status,
				reference.ActiveCount, reference.ExpiredCount, current.ActiveCount, current.ExpiredCount,
				evidenceIDs(reference), evidenceIDs(current))
		} else {
			fmt.Fprintf(&output, "%q: %s → %s\n", current.Name, reference.Status, current.Status)
			fmt.Fprintf(&output, "  Baseline: %d active, %d expired · Evidence IDs: %s\n",
				reference.ActiveCount, reference.ExpiredCount, evidenceIDs(reference))
			fmt.Fprintf(&output, "  Candidate: %d active, %d expired · Evidence IDs: %s\n\n",
				current.ActiveCount, current.ExpiredCount, evidenceIDs(current))
		}
	}
	_, err := io.WriteString(w, output.String())
	return err
}
