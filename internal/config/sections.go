package config

import (
	"encoding/json"
	"maps"
	"slices"
	"time"

	"github.com/ushineko/hayami/internal/view"
)

/*
Setting is one section's own settings in the file: under
`sectionSettings.<key>`, decoded into T (spec 046).

A section that needs a setting declares one Setting value here, and its source
reads it from the configuration the registry hands every source. Before this,
each such setting was a field on the root of Config and a field on panel.Env,
threaded by hand through the CLI, the window and the preferences -- the
interfaces as a root `interfaces` list, the LibreHardwareMonitor address as a
root `lhm`.

**Expand and migrate.** Files written before spec 046 carry the root fields
and nothing under `sectionSettings`. Get reads the section's own entry when it
is there and falls back to the root fields when it is not; Set writes both, so
a build from before spec 046 reading the same file still finds its setting.
Dropping the root fields is a later contract step, once no build that reads
only them is in use.

The zero T is the default: an empty interface list watches nothing, an empty
address is LibreHardwareMonitor's default one.
*/
type Setting[T any] struct {
	// Key is the section's key, as view.Sections lists it.
	Key string

	// legacy reads the root fields a file from before spec 046 carries, and
	// says whether it carried them.
	legacy func(Config) (T, bool)

	// root writes the root fields, so a build from before spec 046 reads the
	// same setting.
	root func(Config, T) Config
}

// Get is the section's settings: its own entry, or the root fields an older
// file carries, or the zero T. An entry that does not decode is treated as
// absent rather than failing the whole file.
func (s Setting[T]) Get(c Config) T {
	if raw, ok := c.SectionSettings[s.Key]; ok {
		var v T
		if err := json.Unmarshal(raw, &v); err == nil {
			return v
		}
	}
	if s.legacy != nil {
		if v, ok := s.legacy(c); ok {
			return v
		}
	}
	var zero T
	return zero
}

// Set is the configuration with the section's settings replaced, under its
// own key and in the root fields both.
func (s Setting[T]) Set(c Config, v T) Config {
	raw, err := json.Marshal(v)
	if err != nil {
		// T is one of the plain structs below; marshalling one cannot fail.
		panic("config: section settings would not encode: " + err.Error())
	}
	m := maps.Clone(c.SectionSettings)
	if m == nil {
		m = map[string]json.RawMessage{}
	}
	m[s.Key] = raw
	c.SectionSettings = m
	if s.root != nil {
		c = s.root(c, v)
	}
	return c
}

// BandwidthSettings are the bandwidth section's: which interfaces it watches,
// and which VPNs have a row on its card (spec 085).
type BandwidthSettings struct {
	Interfaces []string  `json:"interfaces,omitempty"`
	VPNs       []VPNItem `json:"vpns,omitempty"`

	// VPNCheckSeconds is how often a connected VPN is checked, and
	// VPNGraceSeconds how long after connecting it is left alone. Zero is
	// vpn-toggle's default for each: 120 and 15.
	VPNCheckSeconds int `json:"vpnCheckSeconds,omitempty"`
	VPNGraceSeconds int `json:"vpnGraceSeconds,omitempty"`

	// VPNImportOffered is whether the offer to take vpn-toggle's settings has been
	// answered, so that a person who said no is not asked again.
	VPNImportOffered bool `json:"vpnImportOffered,omitempty"`
}

// VPNItem is one chosen VPN: the connection's name, and what the card calls it
// where that is long, as a provider's generated names are.
type VPNItem struct {
	Name   string         `json:"name"`
	Label  string         `json:"label,omitempty"`
	Checks []VPNCheckItem `json:"checks,omitempty"`

	// Keepalive switches the keepalive helper on for this VPN, and NoRedial stops it
	// re-dialling this one when it drops (spec 085 R22, R24).
	Keepalive bool `json:"keepalive,omitempty"`
	NoRedial  bool `json:"noRedial,omitempty"`

	// ReconnectedElsewhere says something other than hayami brings this VPN back, a
	// system service for one, so hayami closes it and never starts it (spec 128).
	ReconnectedElsewhere bool `json:"reconnectedElsewhere,omitempty"`
}

// VPNCheckItem is one health check of a VPN: `ping` a host, or `dns` a name whose
// address must start with a prefix.
type VPNCheckItem struct {
	Type           string `json:"type"`
	Target         string `json:"target"`
	Prefix         string `json:"prefix,omitempty"`
	TimeoutSeconds int    `json:"timeoutSeconds,omitempty"`
}

// CoolerSettings are the cooler section's: where LibreHardwareMonitor serves
// its sensor tree (spec 036), empty for its default address. Settings file
// only, as spec 036 decided: it is set once, to match a changed port.
type CoolerSettings struct {
	LHM string `json:"lhm,omitempty"`
}

// Bandwidth is the bandwidth section's setting.
var Bandwidth = Setting[BandwidthSettings]{
	Key: view.BandwidthInfo.Key,
	legacy: func(c Config) (BandwidthSettings, bool) {
		return BandwidthSettings{Interfaces: slices.Clone(c.Interfaces)}, c.Interfaces != nil
	},
	root: func(c Config, v BandwidthSettings) Config {
		c.Interfaces = slices.Clone(v.Interfaces)
		return c
	},
}

// Cooler is the cooler section's setting.
var Cooler = Setting[CoolerSettings]{
	Key: view.CoolerInfo.Key,
	legacy: func(c Config) (CoolerSettings, bool) {
		return CoolerSettings{LHM: c.LHM}, c.LHM != ""
	},
	root: func(c Config, v CoolerSettings) Config {
		c.LHM = v.LHM
		return c
	},
}

// PeripheralsSettings are the peripherals section's: whether every device goes
// on one line, so the card grows wider rather than taller (spec 071). The
// window's alone; a pane cannot grow, and draws as it did.
type PeripheralsSettings struct {
	OneLine bool `json:"oneLine,omitempty"`
}

// Peripherals is the peripherals section's setting. It is newer than spec 046,
// so there is no root field to read or write.
var Peripherals = Setting[PeripheralsSettings]{Key: view.PeripheralsInfo.Key}

/*
UsageSettings are the Development section's (spec 102): which of the
drawer's parts are drawn, how often the forges are read, and a person's own
GitLab host and keys where they want them rather than the ones found.

The zero value is the default: AI usage shown, the forges off. Each forge is
a network destination, so it is reached only once a person asks for it
(spec 102, #360).

The tokens are kept here, in the settings file, which is written 0600 and is
the same account's as ~/.secrets.env; nothing prints a configuration.
*/
type UsageSettings struct {
	HideAI bool `json:"hideAI,omitempty"`
	GitHub bool `json:"github,omitempty"`
	GitLab bool `json:"gitlab,omitempty"`

	// RefreshMinutes is how old a forge's reading may be before an open
	// drawer reads it again; zero is DefaultRefreshMinutes.
	RefreshMinutes int `json:"refreshMinutes,omitempty"`

	// GitLabHost is the GitLab to read, empty for the one found
	// (GITLAB_HOST in ~/.secrets.env, else glab's).
	GitLabHost string `json:"gitlabHost,omitempty"`

	// GitHubToken and GitLabToken are a person's own, empty for the ones
	// found (gh's; ~/.secrets.env's, else glab's).
	GitHubToken string `json:"githubToken,omitempty"`
	GitLabToken string `json:"gitlabToken,omitempty"`

	// AntigravityThirdParty shows Antigravity's third-party model quota pool
	// ("AG 3p": Claude and GPT models run through agy; spec 126). Off by
	// default because users with first-party Claude or Codex tools often leave
	// it unused.
	AntigravityThirdParty bool `json:"antigravityThirdParty,omitempty"`
}

// DefaultRefreshMinutes is how often a shown forge is read when the settings
// do not say (spec 102 R9).
const DefaultRefreshMinutes = 10

// RefreshChoices are the intervals Preferences offers, in minutes.
func RefreshChoices() []int { return []int{5, 10, 15, 30, 60} }

// Refresh is how old a forge's reading may be.
func (u UsageSettings) Refresh() time.Duration {
	m := u.RefreshMinutes
	if m <= 0 {
		m = DefaultRefreshMinutes
	}
	return time.Duration(m) * time.Minute
}

// Usage is the Development section's setting. It is newer than spec 046, so
// there is no root field to read or write.
var Usage = Setting[UsageSettings]{Key: view.UsageInfo.Key}

// SettingKeys are the sections that declare a setting, for the test that
// holds each to a section this build has.
func SettingKeys() []string {
	return []string{Bandwidth.Key, Cooler.Key, Peripherals.Key, Usage.Key}
}
