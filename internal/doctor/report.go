package doctor

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

type runRecord struct {
	ID         int64   `json:"id"`
	Status     string  `json:"status"`
	Conclusion *string `json:"conclusion"`
	Attempt    int     `json:"run_attempt"`
	HeadSHA    *string `json:"head_sha"`
	HTMLURL    string  `json:"html_url"`
	Repository struct {
		FullName string `json:"full_name"`
	} `json:"repository"`
}

type artifactRecord struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Expired     *bool   `json:"expired"`
	Digest      *string `json:"digest"`
	SizeBytes   *int64  `json:"size_in_bytes"`
	CreatedAt   *string `json:"created_at"`
	UpdatedAt   *string `json:"updated_at"`
	ExpiresAt   *string `json:"expires_at"`
	WorkflowRun *struct {
		ID int64 `json:"id"`
	} `json:"workflow_run"`
}

type artifactPage struct {
	TotalCount *int64            `json:"total_count"`
	Artifacts  *[]artifactRecord `json:"artifacts"`
}

type runSummary struct {
	Repository      string  `json:"repository"`
	ID              int64   `json:"id"`
	Status          string  `json:"status"`
	Conclusion      *string `json:"conclusion"`
	ReportedAttempt int     `json:"reportedAttempt"`
	HeadSHA         *string `json:"headSha"`
	Final           bool    `json:"final"`
}

type artifact struct {
	ID        int64   `json:"id"`
	Name      string  `json:"name"`
	Expired   bool    `json:"expired"`
	Digest    *string `json:"digest"`
	SizeBytes *int64  `json:"sizeBytes"`
	CreatedAt *string `json:"createdAt"`
	UpdatedAt *string `json:"updatedAt"`
	ExpiresAt *string `json:"expiresAt"`
}

type inventory struct {
	Pages          int   `json:"pages"`
	TotalArtifacts int64 `json:"totalArtifacts"`
}

type check struct {
	Name         string     `json:"name"`
	Status       string     `json:"status"`
	ActiveCount  int        `json:"activeCount"`
	ExpiredCount int        `json:"expiredCount"`
	Artifacts    []artifact `json:"artifacts"`
}

type report struct {
	SchemaVersion int        `json:"schemaVersion"`
	Run           runSummary `json:"run"`
	Inventory     inventory  `json:"inventory"`
	Checks        []check    `json:"checks"`
}

func decodeRun(data []byte, expected *target) (runSummary, error) {
	var r runRecord
	if err := json.Unmarshal(data, &r); err != nil {
		return runSummary{}, fmt.Errorf("invalid run JSON: %w", err)
	}
	repo := r.Repository.FullName
	if r.ID <= 0 || r.Attempt <= 0 || !validRepository(repo) || strings.TrimSpace(r.Status) == "" {
		return runSummary{}, errors.New("run metadata requires id, run_attempt, status and repository.full_name")
	}
	if expected != nil && (r.ID != expected.id || !strings.EqualFold(repo, expected.repository)) {
		return runSummary{}, errors.New("run metadata does not match the requested repository and run ID")
	}
	if r.HTMLURL != "" {
		fromURL, err := parseTarget(r.HTMLURL)
		if err != nil || fromURL.id != r.ID || !strings.EqualFold(fromURL.repository, repo) {
			return runSummary{}, errors.New("run html_url does not match its repository and run ID")
		}
	}
	final := r.Status == "completed"
	if final && (r.Conclusion == nil || strings.TrimSpace(*r.Conclusion) == "") {
		return runSummary{}, errors.New("completed run metadata requires a conclusion")
	}
	if r.HeadSHA != nil {
		sha, err := hex.DecodeString(*r.HeadSHA)
		if err != nil || (len(sha) != 20 && len(sha) != 32) {
			return runSummary{}, errors.New("run head_sha is invalid")
		}
	}
	return runSummary{
		Repository: repo, ID: r.ID, Status: r.Status, Conclusion: r.Conclusion,
		ReportedAttempt: r.Attempt, HeadSHA: r.HeadSHA, Final: final,
	}, nil
}

func decodePages(data []byte) ([]artifactPage, error) {
	var pages []artifactPage
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '{' {
		var page artifactPage
		if err := json.Unmarshal(data, &page); err != nil {
			return nil, fmt.Errorf("invalid artifact page JSON: %w", err)
		}
		return []artifactPage{page}, nil
	}
	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, fmt.Errorf("invalid artifact pages JSON: %w", err)
	}
	if len(pages) == 0 {
		return nil, errors.New("artifact inventory needs at least one page")
	}
	return pages, nil
}

func validateArtifact(row artifactRecord, runID int64) (artifact, error) {
	if row.ID <= 0 || strings.TrimSpace(row.Name) == "" || row.Expired == nil {
		return artifact{}, errors.New("artifact metadata requires a positive id, name and expired state")
	}
	if row.WorkflowRun != nil && row.WorkflowRun.ID != runID {
		return artifact{}, fmt.Errorf("artifact %d reports a different workflow run ID", row.ID)
	}
	if row.SizeBytes != nil && *row.SizeBytes < 0 {
		return artifact{}, fmt.Errorf("artifact %d has a negative size", row.ID)
	}
	for _, timestamp := range []*string{row.CreatedAt, row.UpdatedAt, row.ExpiresAt} {
		if timestamp != nil {
			if _, err := time.Parse(time.RFC3339, *timestamp); err != nil {
				return artifact{}, fmt.Errorf("artifact %d has invalid timestamp metadata", row.ID)
			}
		}
	}
	return artifact{
		ID: row.ID, Name: row.Name, Expired: *row.Expired, Digest: row.Digest,
		SizeBytes: row.SizeBytes, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, ExpiresAt: row.ExpiresAt,
	}, nil
}

func decodeArtifacts(data []byte, runID int64) ([]artifact, inventory, error) {
	pages, err := decodePages(data)
	if err != nil {
		return nil, inventory{}, err
	}
	var total int64
	var artifacts []artifact
	ids := make(map[int64]bool)
	for i, page := range pages {
		if page.TotalCount == nil || *page.TotalCount < 0 || page.Artifacts == nil {
			return nil, inventory{}, fmt.Errorf("artifact page %d requires total_count and an artifacts array", i+1)
		}
		if i == 0 {
			total = *page.TotalCount
		} else if *page.TotalCount != total {
			return nil, inventory{}, fmt.Errorf("artifact total_count changed on page %d", i+1)
		}
		if i > 0 && len(*page.Artifacts) == 0 {
			return nil, inventory{}, fmt.Errorf("artifact page %d is unexpectedly empty", i+1)
		}
		for _, row := range *page.Artifacts {
			item, err := validateArtifact(row, runID)
			if err != nil {
				return nil, inventory{}, fmt.Errorf("artifact page %d: %w", i+1, err)
			}
			if ids[item.ID] {
				return nil, inventory{}, fmt.Errorf("artifact ID %d appeared more than once in the inventory", item.ID)
			}
			ids[item.ID] = true
			artifacts = append(artifacts, item)
		}
	}
	if int64(len(artifacts)) != total {
		return nil, inventory{}, fmt.Errorf("incomplete artifact inventory: expected %d artifacts, received %d", total, len(artifacts))
	}
	return artifacts, inventory{Pages: len(pages), TotalArtifacts: total}, nil
}

func diagnose(run runSummary, inv inventory, artifacts []artifact, names []string) report {
	byName := make(map[string][]artifact)
	for _, item := range artifacts {
		byName[item.Name] = append(byName[item.Name], item)
	}
	result := report{SchemaVersion: 1, Run: run, Inventory: inv, Checks: make([]check, 0, len(names))}
	for _, name := range names {
		matches := byName[name]
		if matches == nil {
			matches = []artifact{}
		}
		slices.SortFunc(matches, func(a, b artifact) int {
			switch {
			case a.ID < b.ID:
				return -1
			case a.ID > b.ID:
				return 1
			default:
				return 0
			}
		})
		outcome := check{Name: name, Artifacts: matches}
		for _, item := range matches {
			if item.Expired {
				outcome.ExpiredCount++
			} else {
				outcome.ActiveCount++
			}
		}
		switch {
		case outcome.ActiveCount > 1:
			outcome.Status = "duplicates"
		case outcome.ActiveCount == 1:
			outcome.Status = "available"
		case outcome.ExpiredCount > 0:
			outcome.Status = "expired"
		default:
			outcome.Status = "missing"
		}
		result.Checks = append(result.Checks, outcome)
	}
	return result
}
