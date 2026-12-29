package antigravity

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ushineko/hayami/internal/safetext"
)

// Ceilings on what Normalise keeps from a reply this program does not control.
const (
	maxGroups    = 16
	maxBuckets   = 16
	maxIDLen     = 24
	maxNameLen   = 64
	maxWindowLen = 32
	maxResetLen  = 64
)

/*
Normalise reduces `agy usage --json`'s reply to the compact shape the shared
cache holds.

It strips fields the panel does not need — `conversation_id`, plain-text
`response`, token counts and prose descriptions — so nothing unnecessary lands
in the cache file, and converts `remaining_fraction` (0..1 left) into
`utilization` (0..100 used) to match the other providers in `internal/usage`.
*/
func Normalise(result json.RawMessage) (json.RawMessage, error) {
	var reply rawReply
	if err := json.Unmarshal(result, &reply); err != nil {
		// Do not forward encoding/json's error verbatim: a malformed huge
		// number literal would be echoed into Reason.Detail.
		return nil, wrap(errors.New("invalid JSON reply"))
	}
	if reply.Status != "" && reply.Status != "SUCCESS" {
		return nil, wrap(fmt.Errorf("unexpected status %q", safetext.Printable(reply.Status, 32)))
	}
	if reply.Command == nil || reply.Command.Data == nil || len(reply.Command.Data.Groups) == 0 {
		return nil, wrap(errors.New("no quota groups"))
	}

	usedIDs := map[string]bool{}
	var groups []cacheGroup
	for _, g := range reply.Command.Data.Groups {
		if len(groups) >= maxGroups {
			break
		}
		var buckets []cacheBucket
		for _, b := range g.Buckets {
			if len(buckets) >= maxBuckets {
				break
			}
			if b.RemainingFraction == nil {
				continue
			}
			rem := *b.RemainingFraction
			if math.IsNaN(rem) || math.IsInf(rem, 0) {
				continue
			}
			win := strings.TrimSpace(safetext.Printable(b.Window, maxWindowLen))
			if win == "" {
				continue
			}
			buckets = append(buckets, cacheBucket{
				Window:      win,
				Utilization: clampPercent((1 - clamp01(rem)) * 100),
				ResetsAt:    strings.TrimSpace(safetext.Printable(b.ResetTime, maxResetLen)),
			})
		}
		if len(buckets) == 0 {
			continue
		}
		id := uniqueID(groupID(g), usedIDs)
		groups = append(groups, cacheGroup{
			ID:      id,
			Name:    strings.TrimSpace(safetext.Printable(g.Name, maxNameLen)),
			Buckets: buckets,
		})
	}
	if len(groups) == 0 {
		return nil, wrap(errors.New("no quota buckets"))
	}

	b, err := json.Marshal(normalised{
		Provider: "antigravity",
		Groups:   groups,
	})
	if err != nil {
		return nil, wrap(err)
	}
	return b, nil
}

type rawReply struct {
	Status  string `json:"status"`
	Command *struct {
		Name string `json:"name"`
		Data *struct {
			Groups []rawGroup `json:"groups"`
		} `json:"data"`
	} `json:"command"`
}

type rawGroup struct {
	Name    string      `json:"name"`
	Buckets []rawBucket `json:"buckets"`
}

type rawBucket struct {
	ID                string   `json:"id"`
	Window            string   `json:"window"`
	RemainingFraction *float64 `json:"remaining_fraction"`
	ResetTime         string   `json:"reset_time"`
}

type normalised struct {
	Provider string       `json:"provider"`
	Groups   []cacheGroup `json:"groups"`
}

type cacheGroup struct {
	ID      string        `json:"id"`
	Name    string        `json:"name,omitempty"`
	Buckets []cacheBucket `json:"buckets"`
}

type cacheBucket struct {
	Window      string  `json:"window"`
	Utilization float64 `json:"utilization"`
	ResetsAt    string  `json:"resets_at,omitempty"`
}

// groupID derives the short group slug ("gemini", "3p") from the buckets' ID
// prefixes ("gemini-5h", "3p-weekly"), falling back to a sanitised form of the
// group's display name.
func groupID(g rawGroup) string {
	for _, b := range g.Buckets {
		if prefix, _, ok := strings.Cut(b.ID, "-"); ok {
			if slug := cleanSlug(prefix); slug != "" {
				return slug
			}
		}
	}
	if slug := cleanSlug(g.Name); slug != "" {
		return slug
	}
	return "group"
}

// cleanSlug lowercases s and keeps only ASCII letters, digits, hyphens and
// underscores, capped at maxIDLen bytes, trimming leading/trailing punctuation.
func cleanSlug(s string) string {
	s = strings.ToLower(strings.TrimSpace(safetext.Printable(s, maxNameLen)))
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= maxIDLen {
			break
		}
		if r == ' ' && b.Len() > 0 {
			// Stop at the first word when falling back from a display name.
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), "-_")
}

// uniqueID picks a slug not yet in used, staying within maxIDLen bytes.
func uniqueID(base string, used map[string]bool) string {
	if !used[base] {
		used[base] = true
		return base
	}
	for n := 2; ; n++ {
		suffix := "-" + strconv.Itoa(n)
		stem := base
		if len(stem)+len(suffix) > maxIDLen {
			stem = strings.TrimRight(stem[:max(0, maxIDLen-len(suffix))], "-_")
		}
		candidate := stem + suffix
		if !used[candidate] {
			used[candidate] = true
			return candidate
		}
	}
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampPercent(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}

func wrap(err error) error {
	return &normaliseError{err}
}

type normaliseError struct{ err error }

func (e *normaliseError) Error() string { return "reading agy usage: " + e.err.Error() }
func (e *normaliseError) Unwrap() error { return e.err }
