package rules

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode"
)

//go:embed default_rules.json
var defaultJSON []byte

var accentReplacer = strings.NewReplacer(
	"é", "e", "è", "e", "ê", "e", "ë", "e",
	"à", "a", "â", "a", "ä", "a",
	"î", "i", "ï", "i",
	"ô", "o", "ö", "o",
	"ù", "u", "û", "u", "ü", "u",
	"ç", "c", "œ", "oe", "æ", "ae",
	"’", "'",
)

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
	SafeRootDomains      []string            `json:"safe_root_domains"`
}

type SessionSpec struct {
	PostCallCooldownSeconds int      `json:"post_call_cooldown_seconds"`
	OTPBurstWindowSeconds   int      `json:"otp_burst_window_seconds"`
	OTPBurstThreshold       int      `json:"otp_burst_threshold"`
	SensitivePackages       []string `json:"sensitive_packages"`
	SensitiveDomains        []string `json:"sensitive_domains"`
	OTPKeywords             []string `json:"otp_keywords"`
}

// ValidateUserRules vérifie strictement le format d'un fichier de règles utilisateur (syntaxe, champs inconnus, cohérence et fusion).
func ValidateUserRules(userJSON []byte) (UnifiedRules, error) {
	if len(bytes.TrimSpace(userJSON)) == 0 {
		return UnifiedRules{}, errors.New("le fichier de règles est vide")
	}

	// Décodage strict : rejette les fautes de frappe sur les noms de clés JSON
	dec := json.NewDecoder(bytes.NewReader(userJSON))
	dec.DisallowUnknownFields()

	var user UnifiedRules
	if err := dec.Decode(&user); err != nil {
		return UnifiedRules{}, fmt.Errorf("syntaxe ou champ JSON invalide : %w", err)
	}

	if user.Session.PostCallCooldownSeconds < 0 || user.Session.OTPBurstWindowSeconds < 0 || user.Session.OTPBurstThreshold < 0 {
		return UnifiedRules{}, errors.New("les durées et seuils de session ne peuvent pas être négatifs")
	}

	for brand, domains := range user.Analyzer.ProtectedBrands {
		if NormalizeText(brand) == "" {
			return UnifiedRules{}, errors.New("une clé de marque dans protected_brands est vide")
		}
		if len(cleanSlice(domains, CleanDomain)) == 0 {
			return UnifiedRules{}, fmt.Errorf("la marque %q doit contenir au moins un domaine officiel valide", brand)
		}
	}

	// Vérifie que la fusion avec default_rules.json fonctionne sans erreur
	if _, err := ParseUnified(DefaultJSON(), userJSON); err != nil {
		return UnifiedRules{}, err
	}

	normalizeRules(&user)
	return user, nil
}

// ParseUnified désérialise, valide et normalise le fichier de règles principal (avec surcharges utilisateur optionnelles).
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

	normalizeRules(&main)
	return main, nil
}

func mergeUserOverrides(base *UnifiedRules, user UnifiedRules) {
	activeVer := strings.TrimSuffix(strings.TrimSpace(base.Version), ":user")
	if v := strings.TrimSuffix(strings.TrimSpace(user.Version), ":user"); v != "" {
		activeVer = v
	}
	if activeVer != "" {
		base.Version = activeVer + ":user"
	}

	base.Analyzer.Shorteners = append(base.Analyzer.Shorteners, user.Analyzer.Shorteners...)
	base.Analyzer.RiskyTLDs = append(base.Analyzer.RiskyTLDs, user.Analyzer.RiskyTLDs...)
	base.Analyzer.UrgencyKeywords = append(base.Analyzer.UrgencyKeywords, user.Analyzer.UrgencyKeywords...)
	base.Analyzer.KnownPhishingDomains = append(base.Analyzer.KnownPhishingDomains, user.Analyzer.KnownPhishingDomains...)
	base.Analyzer.SafeRootDomains = append(base.Analyzer.SafeRootDomains, user.Analyzer.SafeRootDomains...)

	if base.Analyzer.ProtectedBrands == nil && len(user.Analyzer.ProtectedBrands) > 0 {
		base.Analyzer.ProtectedBrands = make(map[string][]string)
	}
	for brand, domains := range user.Analyzer.ProtectedBrands {
		base.Analyzer.ProtectedBrands[brand] = append(base.Analyzer.ProtectedBrands[brand], domains...)
	}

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

func normalizeRules(r *UnifiedRules) {
	r.Analyzer.Shorteners = cleanSlice(r.Analyzer.Shorteners, CleanDomain)
	r.Analyzer.KnownPhishingDomains = cleanSlice(r.Analyzer.KnownPhishingDomains, CleanDomain)
	r.Analyzer.SafeRootDomains = cleanSlice(r.Analyzer.SafeRootDomains, CleanDomain)
	r.Analyzer.RiskyTLDs = cleanSlice(r.Analyzer.RiskyTLDs, cleanTLD)
	r.Analyzer.UrgencyKeywords = cleanSlice(r.Analyzer.UrgencyKeywords, NormalizeText)

	normalizedBrands := make(map[string][]string, len(r.Analyzer.ProtectedBrands))
	for brand, domains := range r.Analyzer.ProtectedBrands {
		nb := NormalizeText(brand)
		if nb == "" {
			continue
		}
		normalizedBrands[nb] = cleanSlice(append(normalizedBrands[nb], domains...), CleanDomain)
	}
	r.Analyzer.ProtectedBrands = normalizedBrands

	r.Session.SensitivePackages = cleanSlice(r.Session.SensitivePackages, func(s string) string {
		return strings.ToLower(strings.TrimSpace(s))
	})
	r.Session.SensitiveDomains = cleanSlice(r.Session.SensitiveDomains, CleanDomain)
	r.Session.OTPKeywords = cleanSlice(r.Session.OTPKeywords, NormalizeText)
}

func cleanSlice(items []string, transform func(string) string) []string {
	seen := make(map[string]struct{}, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		v := transform(item)
		if v == "" {
			continue
		}
		if _, exists := seen[v]; !exists {
			seen[v] = struct{}{}
			out = append(out, v)
		}
	}
	return out
}

// CleanDomain normalise un nom de domaine ou une URL en extrayant uniquement l'hôte en minuscules sans "www.".
func CleanDomain(d string) string {
	d = strings.ToLower(strings.TrimSpace(d))
	d = strings.TrimPrefix(d, "https://")
	d = strings.TrimPrefix(d, "http://")
	d = strings.TrimPrefix(d, "www.")
	if idx := strings.IndexByte(d, '/'); idx != -1 {
		d = d[:idx]
	}
	if idx := strings.IndexByte(d, ':'); idx != -1 {
		d = d[:idx]
	}
	return strings.TrimSuffix(d, ".")
}

func cleanTLD(tld string) string {
	tld = strings.ToLower(strings.TrimSpace(tld))
	if tld == "" {
		return ""
	}
	if !strings.HasPrefix(tld, ".") {
		tld = "." + tld
	}
	return tld
}

// NormalizeText passe en minuscules, nettoie les espaces et retire les accents français.
func NormalizeText(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	return accentReplacer.Replace(s)
}

// ContainsWord vérifie si term apparaît en tant que mot ou expression entière dans text.
func ContainsWord(text, term string) bool {
	if term == "" || len(term) > len(text) {
		return false
	}
	offset := 0
	for {
		idx := strings.Index(text[offset:], term)
		if idx == -1 {
			return false
		}
		start := offset + idx
		end := start + len(term)

		leftOK := start == 0 || !isWordChar(rune(text[start-1]))
		rightOK := end == len(text) || !isWordChar(rune(text[end]))
		if leftOK && rightOK {
			return true
		}
		offset = start + 1
	}
}

func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
