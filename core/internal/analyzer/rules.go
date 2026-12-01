package analyzer

import (
	_ "embed"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
)

//go:embed default_rules.json
var defaultRulesJSON []byte

// RawRuleSet représente le format JSON des définitions (distant ou local).
type RawRuleSet struct {
	Version              string              `json:"version"`
	Shorteners           []string            `json:"shorteners"`
	RiskyTLDs            []string            `json:"risky_tlds"`
	ProtectedBrands      map[string][]string `json:"protected_brands"`
	UrgencyKeywords      []string            `json:"urgency_keywords"`
	KnownPhishingDomains []string            `json:"known_phishing_domains"`
}

// compiledRules contient les structures optimisées en mémoire (O(1) lookups).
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
	if err := ReloadRulesFromJSON(defaultRulesJSON, nil); err != nil {
		panic("just-a-guard: impossible de charger default_rules.json : " + err.Error())
	}
}

// CurrentRulesVersion retourne la version des règles actuellement actives en RAM.
func CurrentRulesVersion() string {
	r := activeRules.Load()
	if r == nil {
		return "unknown"
	}
	return r.version
}

// ResetDefaultRules restaure les règles embarquées d'origine.
func ResetDefaultRules() error {
	return ReloadRulesFromJSON(defaultRulesJSON, nil)
}

// ReloadRulesFromJSON valide et charge à chaud un nouveau jeu de règles (et optionnellement des règles utilisateur).
// Zéro accès réseau : reçoit uniquement des octets déjà lus ou téléchargés par l'updater.
func ReloadRulesFromJSON(mainJSON []byte, userOverrideJSON []byte) error {
	var raw RawRuleSet
	if err := json.Unmarshal(mainJSON, &raw); err != nil {
		return errors.New("JSON des règles invalide : " + err.Error())
	}

	// Garde-fou anti-fichier vide/corrompu
	if len(raw.ProtectedBrands) == 0 && len(raw.Shorteners) == 0 && len(raw.KnownPhishingDomains) == 0 {
		return errors.New("jeu de règles rejeté : aucune règle valide trouvée")
	}

	compiled := compileRuleSet(raw)

	// Fusion optionnelle des règles personnalisées de l'utilisateur
	if len(userOverrideJSON) > 0 {
		var userRaw RawRuleSet
		if err := json.Unmarshal(userOverrideJSON, &userRaw); err != nil {
			return errors.New("JSON des règles utilisateur invalide : " + err.Error())
		}
		mergeUserRules(compiled, userRaw)
	}

	activeRules.Store(compiled)
	return nil
}

// UpdateKnownPhishingDomains permet à l'updater d'injecter une liste externe (ex: OpenPhish / URLhaus)
// tout en conservant les heuristiques existantes.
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
		clean := strings.ToLower(strings.TrimSpace(d))
		if clean != "" {
			next.knownPhishing[clean] = true
		}
	}

	activeRules.Store(next)
}

func compileRuleSet(raw RawRuleSet) *compiledRules {
	c := &compiledRules{
		version:         raw.Version,
		shorteners:      make(map[string]bool, len(raw.Shorteners)),
		riskyTLDs:       make([]string, 0, len(raw.RiskyTLDs)),
		protectedBrands: make(map[string][]string, len(raw.ProtectedBrands)),
		urgencyKeywords: make([]string, 0, len(raw.UrgencyKeywords)),
		knownPhishing:   make(map[string]bool, len(raw.KnownPhishingDomains)),
	}

	for _, s := range raw.Shorteners {
		clean := strings.ToLower(strings.TrimSpace(s))
		if clean != "" {
			c.shorteners[clean] = true
		}
	}

	for _, tld := range raw.RiskyTLDs {
		clean := strings.ToLower(strings.TrimSpace(tld))
		if clean != "" {
			if !strings.HasPrefix(clean, ".") {
				clean = "." + clean
			}
			c.riskyTLDs = append(c.riskyTLDs, clean)
		}
	}

	for brand, domains := range raw.ProtectedBrands {
		cleanBrand := normalizeText(strings.TrimSpace(brand))
		if cleanBrand == "" || len(domains) == 0 {
			continue
		}
		cleanDomains := make([]string, 0, len(domains))
		for _, d := range domains {
			cd := strings.ToLower(strings.TrimSpace(d))
			if cd != "" {
				cleanDomains = append(cleanDomains, cd)
			}
		}
		c.protectedBrands[cleanBrand] = cleanDomains
	}

	for _, kw := range raw.UrgencyKeywords {
		// Normalisation automatique : même si un contributeur met des accents dans le JSON, ça marchera !
		cleanKW := normalizeText(strings.TrimSpace(kw))
		if cleanKW != "" {
			c.urgencyKeywords = append(c.urgencyKeywords, cleanKW)
		}
	}

	for _, d := range raw.KnownPhishingDomains {
		clean := strings.ToLower(strings.TrimSpace(d))
		if clean != "" {
			c.knownPhishing[clean] = true
		}
	}

	return c
}

func mergeUserRules(base *compiledRules, user RawRuleSet) {
	for _, s := range user.Shorteners {
		if clean := strings.ToLower(strings.TrimSpace(s)); clean != "" {
			base.shorteners[clean] = true
		}
	}
	for _, tld := range user.RiskyTLDs {
		if clean := strings.ToLower(strings.TrimSpace(tld)); clean != "" {
			if !strings.HasPrefix(clean, ".") {
				clean = "." + clean
			}
			base.riskyTLDs = append(base.riskyTLDs, clean)
		}
	}
	for brand, domains := range user.ProtectedBrands {
		cleanBrand := normalizeText(strings.TrimSpace(brand))
		if cleanBrand != "" && len(domains) > 0 {
			var cleanDomains []string
			for _, d := range domains {
				if cd := strings.ToLower(strings.TrimSpace(d)); cd != "" {
					cleanDomains = append(cleanDomains, cd)
				}
			}
			base.protectedBrands[cleanBrand] = append(base.protectedBrands[cleanBrand], cleanDomains...)
		}
	}
	for _, kw := range user.UrgencyKeywords {
		if cleanKW := normalizeText(strings.TrimSpace(kw)); cleanKW != "" {
			base.urgencyKeywords = append(base.urgencyKeywords, cleanKW)
		}
	}
	for _, d := range user.KnownPhishingDomains {
		if clean := strings.ToLower(strings.TrimSpace(d)); clean != "" {
			base.knownPhishing[clean] = true
		}
	}
}
