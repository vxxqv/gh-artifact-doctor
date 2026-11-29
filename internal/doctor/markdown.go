package doctor

import (
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode"
)

func escapeMarkdown(value string) string {
	var escaped strings.Builder
	for _, character := range value {
		switch {
		case unicode.IsControl(character), unicode.Is(unicode.Bidi_Control, character), character == '\u2028', character == '\u2029':
			fmt.Fprintf(&escaped, "&#92;u%04x", character)
		case character == '-' || character == '/':
			escaped.WriteRune(character)
		case character <= unicode.MaxASCII && (unicode.IsPunct(character) || unicode.IsSymbol(character)):
			// GFM decodes character references as text after recognizing table and inline syntax.
			fmt.Fprintf(&escaped, "&#%d;", character)
		default:
			escaped.WriteRune(character)
		}
	}
	return escaped.String()
}

func writeMarkdownRun(markdown *strings.Builder, run runSummary, savedSnapshot bool) {
	label := fmt.Sprintf("%s · run %d", escapeMarkdown(run.Repository), run.ID)
	if savedSnapshot {
		fmt.Fprintf(markdown, "Saved snapshot · %s", label)
	} else {
		// The repository and run ID went through decodeRun validation.
		fmt.Fprintf(markdown, "[%s](https://github.com/%s/actions/runs/%d)", label, run.Repository, run.ID)
	}
	fmt.Fprintf(markdown, " · Status: %s", escapeMarkdown(run.Status))
	if run.Conclusion != nil {
		fmt.Fprintf(markdown, " (%s)", escapeMarkdown(*run.Conclusion))
	}
	fmt.Fprintf(markdown, " · Reported attempt: %d", run.ReportedAttempt)
}

func evidenceIDs(check check) string {
	if len(check.Artifacts) == 0 {
		return "—"
	}
	ids := make([]string, len(check.Artifacts))
	for i, item := range check.Artifacts {
		ids[i] = strconv.FormatInt(item.ID, 10)
	}
	return strings.Join(ids, ", ")
}

func renderMarkdown(w io.Writer, result report, savedSnapshot bool) error {
	var markdown strings.Builder
	markdown.WriteString("### Artifact Doctor\n\n")
	writeMarkdownRun(&markdown, result.Run, savedSnapshot)
	markdown.WriteString("\n\n")
	if !result.Run.Final {
		markdown.WriteString("> Findings are provisional until the run completes.\n\n")
	}

	markdown.WriteString("| Expected artifact | Status | Active | Expired | Evidence IDs |\n")
	markdown.WriteString("| --- | --- | ---: | ---: | --- |\n")
	for _, check := range result.Checks {
		fmt.Fprintf(&markdown, "| %s | %s | %d | %d | %s |\n",
			escapeMarkdown(check.Name), check.Status, check.ActiveCount, check.ExpiredCount, evidenceIDs(check))
	}
	_, err := io.WriteString(w, markdown.String())
	return err
}
