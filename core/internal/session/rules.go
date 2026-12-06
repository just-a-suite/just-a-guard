package session

import (
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"just-a-guard/core/rules"
)

type compiledSessionRules struct {
	version           string
	postCallCooldown  time.Duration
	otpBurstWindow    time.Duration
	otpBurstThreshold int
	sensitivePackages map[string]bool
	sensitiveDomains  []string
	otpKeywords       []string
}

var activeSessionRules atomic.Pointer[compiledSessionRules]

func init() {
	if err := ResetDefaultRules(); err != nil {
		panic("just-a-guard: impossible de charger les règles session : " + err.Error())
	}
}

func CurrentRulesVersion() string {
	r := activeSessionRules.Load()
	if r == nil {
		return "unknown"
	}
	return r.version
}

func ResetDefaultRules() error {
	return ReloadRulesFromJSON(rules.DefaultJSON(), nil)
}

func ReloadRulesFromJSON(mainJSON []byte, userOverrideJSON []byte) error {
	parsed, err := rules.ParseUnified(mainJSON, userOverrideJSON)
	if err != nil {
		return err
	}
	ApplySpec(parsed.Version, parsed.Session)
	return nil
}

// ApplySpec permet à l'updater d'appliquer directement une spec déjà parsée.
func ApplySpec(version string, spec rules.SessionSpec) {
	cooldown := 120 * time.Second
	if spec.PostCallCooldownSeconds > 0 {
		cooldown = time.Duration(spec.PostCallCooldownSeconds) * time.Second
	}

	otpWindow := 180 * time.Second
	if spec.OTPBurstWindowSeconds > 0 {
		otpWindow = time.Duration(spec.OTPBurstWindowSeconds) * time.Second
	}

	otpThreshold := 2
	if spec.OTPBurstThreshold > 0 {
		otpThreshold = spec.OTPBurstThreshold
	}

	c := &compiledSessionRules{
		version:           version,
		postCallCooldown:  cooldown,
		otpBurstWindow:    otpWindow,
		otpBurstThreshold: otpThreshold,
		sensitivePackages: make(map[string]bool, len(spec.SensitivePackages)),
		sensitiveDomains:  make([]string, 0, len(spec.SensitiveDomains)),
		otpKeywords:       make([]string, 0, len(spec.OTPKeywords)),
	}

	for _, pkg := range spec.SensitivePackages {
		if clean := strings.ToLower(strings.TrimSpace(pkg)); clean != "" {
			c.sensitivePackages[clean] = true
		}
	}

	for _, dom := range spec.SensitiveDomains {
		if clean := rules.CleanDomain(dom); clean != "" && !slices.Contains(c.sensitiveDomains, clean) {
			c.sensitiveDomains = append(c.sensitiveDomains, clean)
		}
	}

	for _, kw := range spec.OTPKeywords {
		if clean := rules.NormalizeText(kw); clean != "" && !slices.Contains(c.otpKeywords, clean) {
			c.otpKeywords = append(c.otpKeywords, clean)
		}
	}

	activeSessionRules.Store(c)
}
