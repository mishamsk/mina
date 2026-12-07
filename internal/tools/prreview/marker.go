package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"strings"
)

// The agent marker is a hidden HTML comment on every post this tool makes, so
// routing can tell agent posts from the authority's own comments. JSON encoding
// escapes '>' so a marker payload can never close the comment early.
const markerOpen = "<!-- mina-pr-review "

var (
	markerPattern = regexp.MustCompile(`<!-- mina-pr-review (\{.*?\}) -->`)
	// The tool-owned marker is the one withMarker appends on the last line;
	// markers quoted earlier in a body are ignored.
	trailingMarker = regexp.MustCompile(`(?m)^<!-- mina-pr-review (\{[^\n]*?\}) -->\s*\z`)
)

// Marker kinds.
const (
	kindRound    = "round"
	kindFinding  = "finding"
	kindReply    = "reply"
	kindAck      = "ack"
	kindNote     = "note"
	kindApproval = "approval"
	kindMerge    = "merge"
	kindEvidence = "evidence"
	kindUpdate   = "update"
)

type marker struct {
	Kind                string         `json:"kind"`
	Round               int            `json:"round,omitempty"`
	Finding             string         `json:"finding,omitempty"`
	Severity            string         `json:"severity,omitempty"`
	BaseSHA             string         `json:"base_sha,omitempty"`
	ReviewedSHA         string         `json:"reviewed_sha,omitempty"`
	Phase               int            `json:"phase,omitempty"`
	Provider            string         `json:"provider,omitempty"`
	ImplementerProvider string         `json:"implementer_provider,omitempty"`
	Sessions            []string       `json:"sessions,omitempty"`
	Counts              map[string]int `json:"counts,omitempty"`
	Signals             []string       `json:"signals,omitempty"`
	Ack                 string         `json:"ack,omitempty"`
	Key                 string         `json:"key,omitempty"`
	HeadSHA             string         `json:"head_sha,omitempty"`
	Fingerprint         string         `json:"fingerprint,omitempty"`
	CarriedFrom         string         `json:"carried_from,omitempty"`
	CaptureSHA          string         `json:"capture_sha,omitempty"`
}

func (m marker) encode() string {
	data, err := json.Marshal(m)
	if err != nil {
		panic(err) // marker holds only plain values
	}
	return markerOpen + string(data) + " -->"
}

func withMarker(body string, m marker) string {
	return strings.TrimRight(body, "\n") + "\n\n" + m.encode()
}

func parseMarker(body string) (marker, bool) {
	match := trailingMarker.FindStringSubmatch(body)
	if match == nil {
		return marker{}, false
	}
	var m marker
	if err := json.Unmarshal([]byte(match[1]), &m); err != nil || m.Kind == "" {
		return marker{}, false
	}
	return m, true
}

// stripMarkers removes markers from text shown to readers of the digest.
func stripMarkers(body string) string {
	return strings.TrimSpace(markerPattern.ReplaceAllString(body, ""))
}

var privacyPatterns = []struct {
	name    string
	pattern *regexp.Regexp
}{
	{"local home path", regexp.MustCompile(`(?i)(^|[^\w./-])(/Users/|/home/|[A-Z]:\\Users\\)[^\s/\\]+`)},
	{"local temp path", regexp.MustCompile(`(/private/var/|/var/folders/|/private/tmp/|/tmp/claude)`)},
	{"agent thread storage", regexp.MustCompile(`\.bb/thread-storage`)},
	{"file URL", regexp.MustCompile(`(?i)file://`)},
	{"tailnet host", regexp.MustCompile(`(?i)\b[a-z0-9-]+(\.[a-z0-9-]+)*\.ts\.net\b`)},
	{"mDNS host", regexp.MustCompile(`(^|[^\w.])[A-Za-z0-9-]+\.local($|[^\w.])`)},
	{"private network address", regexp.MustCompile(`\b(10\.\d{1,3}|192\.168|172\.(1[6-9]|2\d|3[01]))\.\d{1,3}\.\d{1,3}\b`)},
}

// privacyLint rejects text that would publish local machine details on the
// public repository.
func privacyLint(label, text string) error {
	var problems []string
	for _, p := range privacyPatterns {
		if match := p.pattern.FindString(text); match != "" {
			problems = append(problems, fmt.Sprintf("%s %q", p.name, match))
		}
	}
	if host, err := os.Hostname(); err == nil {
		short, _, _ := strings.Cut(host, ".")
		for _, name := range []string{host, short} {
			if len(name) >= 4 && !strings.EqualFold(name, "localhost") && regexp.MustCompile(`(?i)\b`+regexp.QuoteMeta(name)+`\b`).MatchString(text) {
				problems = append(problems, "local machine name")
				break
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("privacy lint rejected %s: %s", label, strings.Join(problems, ", "))
	}
	return nil
}

func shortHash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:8])
}
