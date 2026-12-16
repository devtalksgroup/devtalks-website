package githubapi

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

type Metadata struct {
	FullName, Language, License string
	Stars, Forks                int64
	FetchedAt                   int64
}

var part = regexp.MustCompile("^[A-Za-z0-9_.-]{1,100}$")

func ParseRepository(raw string) (string, string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || !strings.EqualFold(u.Host, "github.com") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
		return "", "", false
	}
	segments := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(segments) != 2 {
		return "", "", false
	}
	owner, repo := segments[0], strings.TrimSuffix(segments[1], ".git")
	if owner == "." || owner == ".." || repo == "." || repo == ".." || !part.MatchString(owner) || !part.MatchString(repo) {
		return "", "", false
	}
	return owner, repo, true
}
func Fetch(ctx context.Context, raw string) (Metadata, error) {
	var m Metadata
	owner, repo, ok := ParseRepository(raw)
	if !ok {
		return m, errors.New("invalid GitHub repository URL")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://api.github.com/repos/"+url.PathEscape(owner)+"/"+url.PathEscape(repo), nil)
	if err != nil {
		return m, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "kerman-dev-community")
	client := http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := client.Do(req)
	if err != nil {
		return m, errors.New("GitHub API unavailable")
	}
	defer res.Body.Close()
	var p struct {
		FullName string `json:"full_name"`
		Stars    int64  `json:"stargazers_count"`
		Forks    int64  `json:"forks_count"`
		Language string `json:"language"`
		Private  bool   `json:"private"`
		License  *struct {
			SPDX string `json:"spdx_id"`
		} `json:"license"`
	}
	if res.StatusCode != 200 || json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&p) != nil || p.Private || p.FullName == "" {
		return m, errors.New("public repository unavailable")
	}
	m = Metadata{FullName: p.FullName, Stars: p.Stars, Forks: p.Forks, Language: p.Language, FetchedAt: time.Now().Unix()}
	if p.License != nil {
		m.License = p.License.SPDX
	}
	return m, nil
}
