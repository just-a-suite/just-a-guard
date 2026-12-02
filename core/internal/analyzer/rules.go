package analyzer

import (
	"strings"
	"sync/atomic"

	"just-a-guard/core/rules"
)

type compiledRules struct {
	version         string
	shorteners      map[string]bool
	riskyTLDs       []string
	protectedBrands map[string][]string
	urgencyKeywords []string
	knownPhishing   map[string]bool
}

var activeRules atomic.Pointer[compiledRules]

func init() {
	if err := ResetDefaultRules(); err != nil {
		panic("just-a-guard: impossible de charger les règles analyzer : " + err.Error())
	}
}

func CurrentRulesVersion() string {
	r := activeRules.Load()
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
	ApplySpec(parsed.Version, parsed.Analyzer)
	return nil
}

// ApplySpec permet à l'updater d'appliquer directement une spec déjà parsée.
func ApplySpec(version string, spec rules.AnalyzerSpec) {
	c := &compiledRules{
		version:         version,
		shorteners:      make(map[string]bool, len(spec.Shorteners)),
		riskyTLDs:       make([]string, 0, len(spec.RiskyTLDs)),
		protectedBrands: make(map[string][]string, len(spec.ProtectedBrands)),
		urgencyKeywords: make([]string, 0, len(spec.UrgencyKeywords)),
		knownPhishing:   make(map[string]bool, len(spec.KnownPhishingDomains)),
	}

	for _, s := range spec.Shorteners {
		if clean := strings.ToLower(strings.TrimSpace(s)); clean != "" {
			c.shorteners[clean] = true
		}
	}

	for _, tld := range spec.RiskyTLDs {
		if clean := strings.ToLower(strings.TrimSpace(tld)); clean != "" {
			if !strings.HasPrefix(clean, ".") {
				clean = "." + clean
			}
			c.riskyTLDs = append(c.riskyTLDs, clean)
		}
	}

	for brand, domains := range spec.ProtectedBrands {
		cleanBrand := rules.NormalizeText(strings.TrimSpace(brand))
		if cleanBrand == "" || len(domains) == 0 {
			continue
		}
		cleanDomains := make([]string, 0, len(domains))
		for _, d := range domains {
			if cd := strings.ToLower(strings.TrimSpace(d)); cd != "" {
				cleanDomains = append(cleanDomains, cd)
			}
		}
		c.protectedBrands[cleanBrand] = cleanDomains
	}

	for _, kw := range spec.UrgencyKeywords {
		if cleanKW := rules.NormalizeText(strings.TrimSpace(kw)); cleanKW != "" {
			c.urgencyKeywords = append(c.urgencyKeywords, cleanKW)
		}
	}

	for _, d := range spec.KnownPhishingDomains {
		if clean := strings.ToLower(strings.TrimSpace(d)); clean != "" {
			c.knownPhishing[clean] = true
		}
	}

	activeRules.Store(c)
}

func UpdateKnownPhishingDomains(domains []string) {
	current := activeRules.Load()
	if current == nil {
		return
	}

	next := &compiledRules{
		version:         current.version,
		shorteners:      current.shorteners,
		riskyTLDs:       current.riskyTLDs,
		protectedBrands: current.protectedBrands,
		urgencyKeywords: current.urgencyKeywords,
		knownPhishing:   make(map[string]bool, len(domains)),
	}

	for _, d := range domains {
		if clean := strings.ToLower(strings.TrimSpace(d)); clean != "" {
			next.knownPhishing[clean] = true
		}
	}

	activeRules.Store(next)
}
