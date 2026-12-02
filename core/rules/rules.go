package rules

import (
	_ "embed"
	"encoding/json"
	"errors"
	"strings"
)

//go:embed default_rules.json
var defaultJSON []byte

// DefaultJSON retourne le contenu brut du fichier de règles par défaut embarqué.
func DefaultJSON() []byte {
	return defaultJSON
}

// UnifiedRules représente la structure complète de default_rules.json.
type UnifiedRules struct {
	Version  string       `json:"version"`
	Analyzer AnalyzerSpec `json:"analyzer"`
	Session  SessionSpec  `json:"session"`
}

type AnalyzerSpec struct {
	Shorteners           []string            `json:"shorteners"`
	RiskyTLDs            []string            `json:"risky_tlds"`
	ProtectedBrands      map[string][]string `json:"protected_brands"`
	UrgencyKeywords      []string            `json:"urgency_keywords"`
	KnownPhishingDomains []string            `json:"known_phishing_domains"`
}

type SessionSpec struct {
	PostCallCooldownSeconds int      `json:"post_call_cooldown_seconds"`
	OTPBurstWindowSeconds   int      `json:"otp_burst_window_seconds"`
	OTPBurstThreshold       int      `json:"otp_burst_threshold"`
	SensitivePackages       []string `json:"sensitive_packages"`
	SensitiveDomains        []string `json:"sensitive_domains"`
	OTPKeywords             []string `json:"otp_keywords"`
}

// ParseUnified désérialise et valide le fichier de règles principal (et fusionne optionnellement les surcharges utilisateur).
func ParseUnified(mainJSON []byte, userOverrideJSON []byte) (UnifiedRules, error) {
	var main UnifiedRules
	if err := json.Unmarshal(mainJSON, &main); err != nil {
		return main, errors.New("JSON des règles invalide : " + err.Error())
	}

	if len(main.Analyzer.ProtectedBrands) == 0 && len(main.Analyzer.Shorteners) == 0 &&
		len(main.Session.SensitivePackages) == 0 && len(main.Session.SensitiveDomains) == 0 {
		return main, errors.New("jeu de règles rejeté : aucune règle valide trouvée")
	}

	if len(userOverrideJSON) > 0 {
		var user UnifiedRules
		if err := json.Unmarshal(userOverrideJSON, &user); err != nil {
			return main, errors.New("JSON des règles utilisateur invalide : " + err.Error())
		}
		mergeUserOverrides(&main, user)
	}

	return main, nil
}

func mergeUserOverrides(base *UnifiedRules, user UnifiedRules) {
	// Fusion Analyzer
	base.Analyzer.Shorteners = append(base.Analyzer.Shorteners, user.Analyzer.Shorteners...)
	base.Analyzer.RiskyTLDs = append(base.Analyzer.RiskyTLDs, user.Analyzer.RiskyTLDs...)
	base.Analyzer.UrgencyKeywords = append(base.Analyzer.UrgencyKeywords, user.Analyzer.UrgencyKeywords...)
	base.Analyzer.KnownPhishingDomains = append(base.Analyzer.KnownPhishingDomains, user.Analyzer.KnownPhishingDomains...)

	if base.Analyzer.ProtectedBrands == nil && len(user.Analyzer.ProtectedBrands) > 0 {
		base.Analyzer.ProtectedBrands = make(map[string][]string)
	}
	for brand, domains := range user.Analyzer.ProtectedBrands {
		base.Analyzer.ProtectedBrands[brand] = append(base.Analyzer.ProtectedBrands[brand], domains...)
	}

	// Fusion Session
	if user.Session.PostCallCooldownSeconds > 0 {
		base.Session.PostCallCooldownSeconds = user.Session.PostCallCooldownSeconds
	}
	if user.Session.OTPBurstWindowSeconds > 0 {
		base.Session.OTPBurstWindowSeconds = user.Session.OTPBurstWindowSeconds
	}
	if user.Session.OTPBurstThreshold > 0 {
		base.Session.OTPBurstThreshold = user.Session.OTPBurstThreshold
	}
	base.Session.SensitivePackages = append(base.Session.SensitivePackages, user.Session.SensitivePackages...)
	base.Session.SensitiveDomains = append(base.Session.SensitiveDomains, user.Session.SensitiveDomains...)
	base.Session.OTPKeywords = append(base.Session.OTPKeywords, user.Session.OTPKeywords...)
}

// NormalizeText passe en minuscules et retire les accents français pour des comparaisons homogènes.
func NormalizeText(s string) string {
	s = strings.ToLower(s)
	replacer := strings.NewReplacer(
		"é", "e", "è", "e", "ê", "e", "ë", "e",
		"à", "a", "â", "a", "ä", "a",
		"î", "i", "ï", "i",
		"ô", "o", "ö", "o",
		"ù", "u", "û", "u", "ü", "u",
		"ç", "c", "’", "'",
	)
	return replacer.Replace(s)
}
