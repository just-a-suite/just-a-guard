package analyzer

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

type ThreatLevel int

const (
	LevelSafe ThreatLevel = iota
	LevelWarning
	LevelCritical
)

type Result struct {
	Level   ThreatLevel
	Reasons []string
}

var (
	urlRegex  = regexp.MustCompile(`(?i)\b((?:https?://|www\.)[^\s<>"{}|\\^` + "`" + `\[\]]+)`)
	ipv4Regex = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
)

// AnalyzeMessage inspecte un texte en mémoire sans aucun accès réseau.
func AnalyzeMessage(sender, body string) Result {
	res := Result{Level: LevelSafe}
	rules := activeRules.Load()
	if rules == nil {
		return res
	}

	normalized := normalizeText(body)

	// 1. Extraction et analyse des liens
	rawURLs := urlRegex.FindAllString(body, -1)
	for _, raw := range rawURLs {
		analyzeURL(raw, rules, &res)
	}

	// 2. Détection d'urgence psychologique
	urgencyHits := 0
	for _, kw := range rules.urgencyKeywords {
		if strings.Contains(normalized, kw) {
			urgencyHits++
		}
	}

	if urgencyHits > 0 && len(rawURLs) > 0 {
		appendUniqueReason(&res, "Le message combine un sentiment d'urgence avec un lien cliquable.")
		escalate(&res, LevelWarning)
	}

	// 3. Numéro mobile standard (06/07) envoyant un lien
	cleanSender := strings.ReplaceAll(strings.TrimSpace(sender), " ", "")
	if (strings.HasPrefix(cleanSender, "06") || strings.HasPrefix(cleanSender, "07") ||
		strings.HasPrefix(cleanSender, "+336") || strings.HasPrefix(cleanSender, "+337")) && len(rawURLs) > 0 {
		appendUniqueReason(&res, "Un numéro de mobile personnel envoie un lien (les organismes officiels utilisent des numéros courts).")
		escalate(&res, LevelWarning)
	}

	return res
}

func analyzeURL(raw string, rules *compiledRules, res *Result) {
	raw = strings.TrimRight(raw, ".,;:!?)")

	if !strings.HasPrefix(strings.ToLower(raw), "http") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return
	}

	// Piège du "@" (Userinfo spoofing)
	if parsed.User != nil {
		appendUniqueReason(res, "Le lien utilise une redirection trompeuse (@) pour masquer le vrai site.")
		escalate(res, LevelCritical)
	}

	host := strings.ToLower(parsed.Hostname())
	if host == "" {
		return
	}

	// Base locale des domaines de phishing connus (OpenPhish / URLhaus / règles)
	if isKnownPhishingHost(host, rules.knownPhishing) {
		appendUniqueReason(res, "Ce site est répertorié dans la base locale des menaces connues.")
		escalate(res, LevelCritical)
	}

	// Lien pointant directement vers une adresse IP
	if ipv4Regex.MatchString(host) || strings.Contains(host, ":") {
		appendUniqueReason(res, "Le lien pointe vers une adresse IP brute plutôt qu'un nom de domaine officiel.")
		escalate(res, LevelCritical)
	}

	// Détection Punycode ou caractères non-ASCII (homoglyphes IDN)
	if strings.Contains(host, "xn--") || containsNonASCII(host) {
		appendUniqueReason(res, "Le lien utilise des caractères spéciaux trompeurs (homoglyphes IDN).")
		escalate(res, LevelCritical)
	}

	// Raccourcisseur d'URL masquant la vraie destination
	if rules.shorteners[host] {
		appendUniqueReason(res, "Le lien masque sa vraie destination via un raccourcisseur d'URL.")
		escalate(res, LevelWarning)
	}

	// Extensions fréquentes dans les campagnes de phishing
	for _, tld := range rules.riskyTLDs {
		if strings.HasSuffix(host, tld) {
			appendUniqueReason(res, "Le site utilise une extension inhabituelle et risquée ("+tld+").")
			escalate(res, LevelWarning)
		}
	}

	// Détection de domaines sosies par segments
	tokens := tokenizeHost(host)
	for brand, officialDomains := range rules.protectedBrands {
		if containsToken(tokens, brand) && !isOfficialHost(host, officialDomains) {
			appendUniqueReason(res, "Le lien imite l'organisme « "+brand+" » mais ne pointe pas vers son site officiel.")
			escalate(res, LevelCritical)
		}
	}
}

func isKnownPhishingHost(host string, known map[string]bool) bool {
	if known[host] {
		return true
	}
	// Vérifie également les domaines parents (ex: ://site-pirate.com si site-pirate.com est bloqué)
	parts := strings.Split(host, ".")
	for i := 1; i < len(parts)-1; i++ {
		parent := strings.Join(parts[i:], ".")
		if known[parent] {
			return true
		}
	}
	return false
}

func tokenizeHost(host string) []string {
	return strings.FieldsFunc(host, func(r rune) bool {
		return r == '.' || r == '-' || r == '_'
	})
}

func containsToken(tokens []string, target string) bool {
	for _, t := range tokens {
		if t == target {
			return true
		}
	}
	return false
}

func containsNonASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] > unicode.MaxASCII {
			return true
		}
	}
	return false
}

func isOfficialHost(host string, officials []string) bool {
	for _, off := range officials {
		if host == off || strings.HasSuffix(host, "."+off) {
			return true
		}
	}
	return false
}

func escalate(res *Result, target ThreatLevel) {
	if target > res.Level {
		res.Level = target
	}
}

func appendUniqueReason(res *Result, reason string) {
	for _, r := range res.Reasons {
		if r == reason {
			return
		}
	}
	res.Reasons = append(res.Reasons, reason)
}

func normalizeText(s string) string {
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
