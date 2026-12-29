package usage

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ushineko/hayami/internal/safetext"
)

// Window is one quota: how much of it is used and when it starts again.
//
// Neutral on purpose. Claude and Codex report different shapes and different
// timestamp formats, and both become this at the edge, so nothing downstream
// knows or cares which provider a window came from.
type Window struct {
	// Name is what the window is called in a caption: "5h", "7d", "month".
	Name string

	// Fraction is 0..1. The providers report percentages; the conversion
	// happens here so there is one place to be wrong.
	Fraction float64

	// ResetsAt is when the window starts again. Zero means the provider did
	// not say, which is common for a limit that has never been approached.
	ResetsAt time.Time

	// Detail is anything the bar cannot carry: the used and limit values of a
	// limit that reports them. Empty for most windows.
	Detail string

	// Used and Limit are Detail's two amounts kept apart, in the form the
	// widget this replaces prints them: "$250.00" and "$1000.00" for a
	// Claude spend, "300.5" and "1200" for a Codex limit. The terminal pane
	// arranges them itself, so it needs them as two values rather than one
	// joined string. Empty for a window with no amounts.
	Used  string
	Limit string

	// Severity is the provider's own verdict on a spend: "normal",
	// "warning", "critical". Empty where the provider gives none, which is
	// every window except a Claude spend.
	//
	// Kept rather than re-derived from the percentage, because the API
	// decides what counts as concerning for a budget and the widget honours
	// that.
	Severity string

	// Span is how long the window is. Zero means the provider did not say,
	// which is the case for a monthly spend and for a Business limit.
	//
	// It is kept because a name is not a duration: "5h" and "weekly" sort by
	// length only if something knows what they mean, and the panel picks the
	// window its bar is about by length. A zero span is treated as the
	// longest there is, which is what an allowance with no stated period is.
	Span time.Duration

	// Group names an independent quota pool inside one cached payload (for
	// example Antigravity's "gemini" and "3p" pools, spec 126). Empty when
	// every window in the payload belongs to the account directly.
	Group string
}

// claudePayload is the part of Anthropic's reply this program reads.
//
// The payload carries perhaps thirty more keys, most of them null and several
// with names that are plainly internal. Decoding two of them is not laziness:
// a struct that named every field would be a struct that broke when one was
// renamed, and holding the rest opaque is what spec 002 was for.
type claudePayload struct {
	FiveHour *claudeWindow `json:"five_hour"`
	SevenDay *claudeWindow `json:"seven_day"`

	// Spend is what an account on a budget reports instead of windows. A Max
	// plan carries the windows and leaves this disabled; a Team account
	// leaves the windows null and reports here. Both shapes arrive in the
	// same field, so both are read and whichever is present is drawn.
	Spend *claudeSpend `json:"spend"`
}

// claudeSpend is a budget: how much of it is gone, in money the payload
// declares the currency of.
//
// Unlike the Codex individual limit, this one does name its currency, so a
// symbol here is reporting what the source said rather than assuming it.
type claudeSpend struct {
	Enabled  bool         `json:"enabled"`
	Percent  float64      `json:"percent"`
	Severity string       `json:"severity"`
	Used     *claudeMoney `json:"used"`
	Limit    *claudeMoney `json:"limit"`
}

// claudeMoney is an amount in minor units with the exponent to place the
// point: 102371 with exponent 2 is 1023.71.
type claudeMoney struct {
	AmountMinor int64  `json:"amount_minor"`
	Currency    string `json:"currency"`
	Exponent    int    `json:"exponent"`
}

// String is the amount with its symbol, or with its code when the symbol is
// not one this program knows. An unknown currency is written out rather than
// guessed at.
func (m *claudeMoney) String() string {
	if m == nil {
		return ""
	}
	v := float64(m.AmountMinor) / pow10(m.Exponent)
	switch m.Currency {
	case "USD":
		return "$" + strconv.FormatFloat(v, 'f', m.Exponent, 64)
	case "":
		return strconv.FormatFloat(v, 'f', m.Exponent, 64)
	default:
		return strconv.FormatFloat(v, 'f', m.Exponent, 64) + " " + m.Currency
	}
}

// pow10 is ten to the power of a small non-negative exponent.
func pow10(n int) float64 {
	v := 1.0
	for range n {
		v *= 10
	}
	return v
}

type claudeWindow struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    string  `json:"resets_at"`
}

// ClaudeWeekOnly reports whether a Claude payload has a seven-day window and no
// five-hour one, which is how a store saying "max" shows it is on Ultra (spec
// 083). Empty or unreadable data shows nothing, and neither does a payload
// with no windows: an account with no reading is not an account with no
// five-hour window.
func ClaudeWeekOnly(data json.RawMessage) bool {
	if len(data) == 0 {
		return false
	}
	var p claudePayload
	if json.Unmarshal(data, &p) != nil {
		return false
	}
	return p.SevenDay != nil && p.FiveHour == nil
}

// Claude reads the windows out of a Claude payload.
//
// A window the payload does not carry is absent rather than zero: a quota at
// nought per cent and a quota nobody reported are different claims, and a
// panel that drew an empty bar for the second would be making one up.
func Claude(now time.Time, data json.RawMessage) ([]Window, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var p claudePayload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("reading the Claude usage payload: %w", err)
	}

	var out []Window
	if w := p.FiveHour; w != nil {
		out = append(out, Window{
			Name:     "5h",
			Fraction: w.Utilization / 100,
			ResetsAt: isoTime(w.ResetsAt),
			Span:     5 * time.Hour,
		})
	}
	if w := p.SevenDay; w != nil {
		out = append(out, Window{
			Name:     "7d",
			Fraction: w.Utilization / 100,
			ResetsAt: isoTime(w.ResetsAt),
			Span:     7 * 24 * time.Hour,
		})
	}
	if sp := p.Spend; sp != nil && sp.Enabled {
		w := Window{
			Name: "spend", Fraction: sp.Percent / 100, ResetsAt: NextMonth(now),
			Used: sp.Used.String(), Limit: sp.Limit.String(), Severity: sp.Severity,
		}
		if w.Used != "" {
			w.Detail = w.Used
			if w.Limit != "" {
				w.Detail += " / " + w.Limit
			}
		}
		out = append(out, w)
	}
	return out, nil
}

// codexPayload is the part of the Codex app-server's reply this program reads.
type codexPayload struct {
	Primary   *codexWindow `json:"primary"`
	Secondary *codexWindow `json:"secondary"`

	// IndividualLimit is a Business account's own allowance. Its used and
	// limit arrive as strings, and the app-server does not declare their unit
	// as currency, so nothing here adds a symbol.
	IndividualLimit *codexLimit `json:"individual_limit"`
}

type codexWindow struct {
	Utilization   float64 `json:"utilization"`
	WindowMinutes int     `json:"window_minutes"`
	ResetsAt      int64   `json:"resets_at"`
}

type codexLimit struct {
	Utilization float64 `json:"utilization"`
	ResetsAt    int64   `json:"resets_at"`
	Used        string  `json:"used"`
	Limit       string  `json:"limit"`
}

// Codex reads the windows out of a Codex payload.
func Codex(data json.RawMessage) ([]Window, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var p codexPayload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("reading the Codex usage payload: %w", err)
	}

	var out []Window
	if w := p.Primary; w != nil {
		out = append(out, Window{
			Name:     windowName(w.WindowMinutes),
			Fraction: w.Utilization / 100,
			ResetsAt: epochTime(w.ResetsAt),
			Span:     windowSpan(w.WindowMinutes),
		})
	}
	if w := p.Secondary; w != nil {
		out = append(out, Window{
			Name:     windowName(w.WindowMinutes),
			Fraction: w.Utilization / 100,
			ResetsAt: epochTime(w.ResetsAt),
			Span:     windowSpan(w.WindowMinutes),
		})
	}
	if l := p.IndividualLimit; l != nil {
		out = append(out, Window{
			Name:     "limit",
			Fraction: l.Utilization / 100,
			ResetsAt: epochTime(l.ResetsAt),
			Detail:   amount(l.Used) + " / " + amount(l.Limit),
			Used:     reported(l.Used),
			Limit:    reported(l.Limit),
		})
	}
	return out, nil
}

// windowName turns a duration in minutes into the short name a caption uses.
// The app-server reports the real duration rather than a label, so a window
// that changes length is named for what it is rather than for what it was.
func windowName(minutes int) string {
	switch {
	case minutes <= 0:
		return "window"
	case minutes%(60*24) == 0:
		return strconv.Itoa(minutes/(60*24)) + "d"
	case minutes%60 == 0:
		return strconv.Itoa(minutes/60) + "h"
	default:
		return strconv.Itoa(minutes) + "m"
	}
}

// windowSpan is a reported duration in minutes as a duration. A window the
// app-server did not put a length on has no span, which the panel reads as
// "longer than any window that does".
func windowSpan(minutes int) time.Duration {
	if minutes <= 0 {
		return 0
	}
	return time.Duration(minutes) * time.Minute
}

// amount tidies a reported number without giving it a unit.
//
// No currency symbol. The app-server does not declare these units as currency
// and the program this replaces makes the same point in its own README; a
// panel that printed a dollar sign would be asserting something the source
// never said.
func amount(s string) string {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	return strconv.FormatFloat(f, 'f', 2, 64)
}

// reported is an amount as compact as it can be written without losing a
// cent: two decimals at most, and trailing zeros dropped, so 1200.00 is "1200"
// and 300.50 is "300.5". The widget writes the Codex limit this way.
func reported(s string) string {
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return s
	}
	out := strconv.FormatFloat(f, 'f', 2, 64)
	out = strings.TrimRight(out, "0")
	return strings.TrimSuffix(out, ".")
}

// isoTime reads a timestamp the way Claude writes one. An unparseable or empty
// value is no time rather than an error: a missing reset is ordinary.
func isoTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{time.RFC3339Nano, time.RFC3339} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// NextMonth is the first instant of the month after now, in local time.
//
// A derived value, and the only one in this package. The payload carries no
// reset for the monthly credit cap, so Claude Code's own /usage screen
// computes first-of-next-month locally and shows that; the program this one
// replaces does the same, and a panel that said nothing where the official
// screen says a date would look like it had lost the number.
func NextMonth(now time.Time) time.Time {
	y, m := now.Year(), now.Month()
	if m == time.December {
		return time.Date(y+1, time.January, 1, 0, 0, 0, 0, now.Location())
	}
	return time.Date(y, m+1, 1, 0, 0, 0, 0, now.Location())
}

// epochTime reads a timestamp the way Codex writes one.
func epochTime(v int64) time.Time {
	if v <= 0 {
		return time.Time{}
	}
	return time.Unix(v, 0)
}

// antigravityPayload is the normalised Antigravity reply held in the cache
// (spec 126).
type antigravityPayload struct {
	Groups []antigravityGroup `json:"groups"`
}

type antigravityGroup struct {
	ID      string              `json:"id"`
	Name    string              `json:"name"`
	Buckets []antigravityBucket `json:"buckets"`
}

type antigravityBucket struct {
	Window      string   `json:"window"`
	Utilization *float64 `json:"utilization"`
	ResetsAt    string   `json:"resets_at"`
}

// Ceilings enforced when decoding a cached Antigravity payload so a forged
// cache entry cannot bypass internal/antigravity.Normalise (B3/B4).
const (
	maxAntigravityGroups    = 16
	maxAntigravityBuckets   = 16
	maxAntigravityIDLen     = 24
	maxAntigravityWindowLen = 32
)

// Antigravity reads the windows out of a normalised Antigravity payload.
// Each group's windows carry its short ID in Group so one cache file yields
// separate visual accounts ("AG gemini", "AG 3p").
func Antigravity(data json.RawMessage) ([]Window, error) {
	if len(data) == 0 {
		return nil, nil
	}
	var p antigravityPayload
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("reading the Antigravity usage payload: %w", err)
	}

	var out []Window
	seenGroups := map[string]bool{}
	for _, g := range p.Groups {
		if len(seenGroups) >= maxAntigravityGroups {
			break
		}
		id := cleanGroupID(g.ID)
		if id == "" || seenGroups[id] {
			continue
		}
		var group []Window
		for _, b := range g.Buckets {
			if len(group) >= maxAntigravityBuckets {
				break
			}
			if b.Utilization == nil {
				continue
			}
			name, span := antigravityWindow(b.Window)
			if name == "" {
				continue
			}
			group = append(group, Window{
				Name:     name,
				Fraction: clampFraction(*b.Utilization / 100),
				ResetsAt: isoTime(b.ResetsAt),
				Span:     span,
				Group:    id,
			})
		}
		if len(group) == 0 {
			continue
		}
		seenGroups[id] = true
		sortWindowsBySpan(group)
		out = append(out, group...)
	}
	return out, nil
}

// cleanGroupID validates and bounds a cached group ID to ASCII [a-z0-9_-].
func cleanGroupID(s string) string {
	s = strings.ToLower(strings.TrimSpace(safetext.Printable(s, maxAntigravityIDLen)))
	var b strings.Builder
	for _, r := range s {
		if b.Len() >= maxAntigravityIDLen {
			break
		}
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_' {
			b.WriteRune(r)
		}
	}
	return strings.Trim(b.String(), "-_")
}

// antigravityWindow turns Antigravity's bucket window string into hayami's
// short caption name and span. Reserved Claude/Codex window names ("spend",
// "limit") are rejected so a forged entry cannot alter view formatting.
func antigravityWindow(raw string) (string, time.Duration) {
	w := strings.TrimSpace(safetext.Printable(raw, maxAntigravityWindowLen))
	switch w {
	case "5h":
		return "5h", 5 * time.Hour
	case "weekly":
		return "7d", 7 * 24 * time.Hour
	case "spend", "limit":
		return "", 0
	default:
		return w, 0
	}
}

// sortWindowsBySpan orders shorter positive spans first (5h before 7d),
// leaving zero-span entries last and preserving relative order on ties.
func sortWindowsBySpan(ws []Window) {
	sort.SliceStable(ws, func(i, j int) bool {
		a, b := ws[i].Span, ws[j].Span
		if a == b {
			return false
		}
		if a == 0 {
			return false
		}
		if b == 0 {
			return true
		}
		return a < b
	})
}

func clampFraction(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
