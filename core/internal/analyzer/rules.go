package analyzer

import (
	"net/url"
	"strings"
	"sync/atomic"

	"just-a-guard/core/rules"
)

type compiledRules struct {
	version           string
	shorteners        map[string]bool
	riskyTLDs         []string
	protectedBrands   map[string][]string
	urgencyKeywords   []string
	safeRootDomains   map[string]bool
	baseKnownPhishing map[string]bool
	knownPhishing     map[string]bool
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

// IsSafeRootDomain indique si un domaine racine partagé est protégé contre un blocage global par les feeds externes.
func IsSafeRootDomain(host string) bool {
	r := activeRules.Load()
	if r == nil {
		return false
	}
	clean := extractHost(host)
	return r.safeRootDomains[clean]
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
		version:           version,
		shorteners:        make(map[string]bool, len(spec.Shorteners)),
		riskyTLDs:         make([]string, 0, len(spec.RiskyTLDs)),
		protectedBrands:   make(map[string][]string, len(spec.ProtectedBrands)),
		urgencyKeywords:   make([]string, 0, len(spec.UrgencyKeywords)),
		safeRootDomains:   make(map[string]bool, len(spec.SafeRootDomains)),
		baseKnownPhishing: make(map[string]bool, len(spec.KnownPhishingDomains)),
		knownPhishing:     make(map[string]bool, len(spec.KnownPhishingDomains)),
	}

	for _, s := range spec.SafeRootDomains {
		if clean := extractHost(s); clean != "" {
			c.safeRootDomains[clean] = true
		}
	}

	// Préserve les éventuels domaines issus d'un feed externe déjà chargés en mémoire
	if prev := activeRules.Load(); prev != nil {
		for h := range prev.knownPhishing {
			if !prev.baseKnownPhishing[h] && !c.safeRootDomains[h] {
				c.knownPhishing[h] = true
			}
		}
	}

	for _, s := range spec.Shorteners {
		if clean := extractHost(s); clean != "" {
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
			if cd := extractHost(d); cd != "" {
				cleanDomains = append(cleanDomains, cd)
			}
		}
		if len(cleanDomains) > 0 {
			c.protectedBrands[cleanBrand] = cleanDomains
		}
	}

	for _, kw := range spec.UrgencyKeywords {
		if cleanKW := rules.NormalizeText(strings.TrimSpace(kw)); cleanKW != "" {
			c.urgencyKeywords = append(c.urgencyKeywords, cleanKW)
		}
	}

	for _, d := range spec.KnownPhishingDomains {
		if clean := extractHost(d); clean != "" && !c.safeRootDomains[clean] {
			c.baseKnownPhishing[clean] = true
			c.knownPhishing[clean] = true
		}
	}

	activeRules.Store(c)
}

// UpdateKnownPhishingDomains met à jour la liste dynamique des menaces (ex: OpenPhish) sans écraser les règles statiques.
func UpdateKnownPhishingDomains(entries []string) {
	current := activeRules.Load()
	if current == nil {
		return
	}

	merged := make(map[string]bool, len(current.baseKnownPhishing)+len(entries))
	for h := range current.baseKnownPhishing {
		if !current.safeRootDomains[h] {
			merged[h] = true
		}
	}
	for _, raw := range entries {
		if host := extractHost(raw); host != "" && !current.safeRootDomains[host] {
			merged[host] = true
		}
	}

	next := &compiledRules{
		version:           current.version,
		shorteners:        current.shorteners,
		riskyTLDs:         current.riskyTLDs,
		protectedBrands:   current.protectedBrands,
		urgencyKeywords:   current.urgencyKeywords,
		safeRootDomains:   current.safeRootDomains,
		baseKnownPhishing: current.baseKnownPhishing,
		knownPhishing:     merged,
	}

	activeRules.Store(next)
}

// extractHost normalise aussi bien un domaine nu ("evil.com") qu'une URL complète ("https://evil.com").
func extractHost(raw string) string {
	raw = strings.ToLower(strings.TrimSpace(raw))
	if raw == "" {
		return ""
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	host := strings.TrimPrefix(parsed.Hostname(), "www.")
	return strings.TrimSuffix(host, ".")
}
