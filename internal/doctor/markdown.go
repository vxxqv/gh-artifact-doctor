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

func renderMarkdown(w io.Writer, result report, savedSnapshot bool) error {
	var markdown strings.Builder
	run := result.Run
	markdown.WriteString("### Artifact Doctor\n\n")

	label := fmt.Sprintf("%s · run %d", escapeMarkdown(run.Repository), run.ID)
	if savedSnapshot {
		fmt.Fprintf(&markdown, "Saved snapshot · %s", label)
	} else {
		// The repository and run ID went through decodeRun validation.
		fmt.Fprintf(&markdown, "[%s](https://github.com/%s/actions/runs/%d)", label, run.Repository, run.ID)
	}
	fmt.Fprintf(&markdown, " · Status: %s", escapeMarkdown(run.Status))
	if run.Conclusion != nil {
		fmt.Fprintf(&markdown, " (%s)", escapeMarkdown(*run.Conclusion))
	}
	fmt.Fprintf(&markdown, " · Reported attempt: %d\n\n", run.ReportedAttempt)
	if !run.Final {
		markdown.WriteString("> Findings are provisional until the run completes.\n\n")
	}

	markdown.WriteString("| Expected artifact | Status | Active | Expired | Evidence IDs |\n")
	markdown.WriteString("| --- | --- | ---: | ---: | --- |\n")
	for _, check := range result.Checks {
		var ids []string
		for _, item := range check.Artifacts {
			ids = append(ids, strconv.FormatInt(item.ID, 10))
		}
		evidence := "—"
		if len(ids) > 0 {
			evidence = strings.Join(ids, ", ")
		}
		fmt.Fprintf(&markdown, "| %s | %s | %d | %d | %s |\n",
			escapeMarkdown(check.Name), check.Status, check.ActiveCount, check.ExpiredCount, evidence)
	}
	_, err := io.WriteString(w, markdown.String())
	return err
}
