package doctor

import (
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

const repositoryPattern = "([A-Za-z0-9][A-Za-z0-9-]{0,38})/([A-Za-z0-9_.-]+)"

var (
	repositoryName = regexp.MustCompile("^" + repositoryPattern + "$")
	runPath        = regexp.MustCompile("^/" + repositoryPattern + "/actions/runs/([0-9]+)/?$")
)

type target struct {
	repository string
	id         int64
}

func validRepository(name string) bool {
	parts := repositoryName.FindStringSubmatch(name)
	return len(parts) != 0 && parts[2] != "." && parts[2] != ".."
}

func parseTarget(raw string) (target, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") || u.User != nil || u.Opaque != "" {
		return target{}, errors.New("expected an HTTPS github.com Actions run URL")
	}
	if strings.Contains(u.Path, "/attempts/") {
		return target{}, errors.New("use the run URL without /attempts/N for the run-level artifact list")
	}
	match := runPath.FindStringSubmatch(u.EscapedPath())
	if len(match) == 0 {
		return target{}, errors.New("expected https://github.com/OWNER/REPO/actions/runs/ID with a numeric run ID")
	}
	repository := match[1] + "/" + match[2]
	id, err := strconv.ParseInt(match[3], 10, 64)
	if err != nil || id <= 0 || !validRepository(repository) {
		return target{}, errors.New("invalid repository or run ID in the Actions run URL")
	}
	return target{repository: repository, id: id}, nil
}

func (t target) endpoint() string {
	return fmt.Sprintf("repos/%s/actions/runs/%d", t.repository, t.id)
}
