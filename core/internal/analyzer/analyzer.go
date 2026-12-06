package analyzer

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"just-a-guard/core/rules"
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
	urlRegex      = regexp.MustCompile(`(?i)\b((?:https?://|www\.)[^\s<>"{}|\\^` + "`" + `\[\]]+)`)
	bareHostRegex = regexp.MustCompile(`(?i)\b([a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)+(?:/[^\s<>"{}|\\^` + "`" + `\[\]]*)?)\b`)
	ipv4Regex     = regexp.MustCompile(`^\d{1,3}(\.\d{1,3}){3}$`)
)

// AnalyzeMessage inspecte un texte en mémoire sans aucun accès réseau.
func AnalyzeMessage(sender, body string) Result {
	res := Result{Level: LevelSafe}
	compiled := activeRules.Load()
	if compiled == nil {
		return res
	}

	normalized := rules.NormalizeText(body)

	// 1. Extraction et analyse des liens (avec ou sans schéma http/www)
	rawURLs := extractAllURLs(body, compiled)
	var hosts []string
	for _, raw := range rawURLs {
		if h := analyzeURL(raw, compiled, &res); h != "" {
			hosts = append(hosts, h)
		}
	}

	// 2. Détection d'usurpation de marque citée dans le texte mais absente des domaines officiels
	if len(hosts) > 0 {
		for brand, officialDomains := range compiled.protectedBrands {
			if rules.ContainsWord(normalized, brand) && !anyHostOfficial(hosts, officialDomains) {
				appendUniqueReason(&res, "Le message mentionne « "+brand+" » mais renvoie vers un site non officiel.")
				escalate(&res, LevelCritical)
			}
		}
	}

	// 3. Détection d'urgence psychologique
	urgencyHits := 0
	for _, kw := range compiled.urgencyKeywords {
		if rules.ContainsWord(normalized, kw) {
			urgencyHits++
		}
	}

	if urgencyHits > 0 && len(rawURLs) > 0 {
		appendUniqueReason(&res, "Le message combine un sentiment d'urgence avec un lien cliquable.")
		escalate(&res, LevelWarning)
	}

	// 4. Numéro mobile standard (06/07) envoyant un lien
	cleanSender := strings.ReplaceAll(strings.TrimSpace(sender), " ", "")
	if (strings.HasPrefix(cleanSender, "06") || strings.HasPrefix(cleanSender, "07") ||
		strings.HasPrefix(cleanSender, "+336") || strings.HasPrefix(cleanSender, "+337")) && len(rawURLs) > 0 {
		appendUniqueReason(&res, "Un numéro de mobile personnel envoie un lien (les organismes officiels utilisent des numéros courts).")
		escalate(&res, LevelWarning)
	}

	return res
}

func extractAllURLs(body string, compiled *compiledRules) []string {
	found := urlRegex.FindAllString(body, -1)
	seen := make(map[string]struct{}, len(found))
	for _, u := range found {
		seen[strings.ToLower(u)] = struct{}{}
	}

	// Capture les domaines nus (ex: "ameli-info.xyz" ou "bit.ly/abc") ignorés par urlRegex
	for _, candidate := range bareHostRegex.FindAllString(body, -1) {
		low := strings.ToLower(candidate)
		alreadyCovered := false
		for existing := range seen {
			if strings.Contains(existing, low) {
				alreadyCovered = true
				break
			}
		}
		if alreadyCovered {
			continue
		}

		hostPart := low
		if idx := strings.IndexByte(hostPart, '/'); idx != -1 {
			hostPart = hostPart[:idx]
		}

		if isLikelyDomain(hostPart, compiled) {
			found = append(found, candidate)
			seen[low] = struct{}{}
		}
	}
	return found
}

func isLikelyDomain(host string, compiled *compiledRules) bool {
	if ipv4Regex.MatchString(host) || compiled.shorteners[host] || isKnownPhishingHost(host, compiled.knownPhishing) {
		return true
	}
	for _, tld := range compiled.riskyTLDs {
		if strings.HasSuffix(host, tld) {
			return true
		}
	}
	for _, officials := range compiled.protectedBrands {
		if isOfficialHost(host, officials) {
			return true
		}
	}
	// Domaines standards courants (.fr, .com, .org, .net, .gouv.fr, .eu) avec au moins 2 lettres avant le point
	commonTLDs := []string{".fr", ".com", ".net", ".org", ".gouv.fr", ".eu", ".co", ".io"}
	for _, tld := range commonTLDs {
		if strings.HasSuffix(host, tld) && len(host) > len(tld)+1 {
			return true
		}
	}
	return false
}

func analyzeURL(raw string, compiled *compiledRules, res *Result) string {
	raw = strings.TrimRight(raw, ".,;:!?)")

	if !strings.HasPrefix(strings.ToLower(raw), "http") {
		raw = "https://" + raw
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}

	// Piège du "@" (Userinfo spoofing)
	if parsed.User != nil {
		appendUniqueReason(res, "Le lien utilise une redirection trompeuse (@) pour masquer le vrai site.")
		escalate(res, LevelCritical)
	}

	host := strings.ToLower(parsed.Hostname())
	if host == "" {
		return ""
	}

	// Base locale des domaines de phishing connus (OpenPhish / URLhaus / règles)
	if isKnownPhishingHost(host, compiled.knownPhishing) {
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
	if compiled.shorteners[host] {
		appendUniqueReason(res, "Le lien masque sa vraie destination via un raccourcisseur d'URL.")
		escalate(res, LevelWarning)
	}

	// Extensions fréquentes dans les campagnes de phishing
	for _, tld := range compiled.riskyTLDs {
		if strings.HasSuffix(host, tld) {
			appendUniqueReason(res, "Le site utilise une extension inhabituelle et risquée ("+tld+").")
			escalate(res, LevelWarning)
		}
	}

	// Détection de domaines sosies par segments ou inclusion sur marque longue
	tokens := tokenizeHost(host)
	for brand, officialDomains := range compiled.protectedBrands {
		if matchesBrandInHost(host, tokens, brand) && !isOfficialHost(host, officialDomains) {
			appendUniqueReason(res, "Le lien imite l'organisme « "+brand+" » mais ne pointe pas vers son site officiel.")
			escalate(res, LevelCritical)
		}
	}

	return host
}

func matchesBrandInHost(host string, tokens []string, brand string) bool {
	if strings.Contains(brand, " ") {
		parts := strings.Fields(brand)
		for i := 0; i <= len(tokens)-len(parts); i++ {
			if slices.Equal(tokens[i:i+len(parts)], parts) {
				return true
			}
		}
		// Teste aussi la version collée en préfixe/suffixe d'un token (ex: "assurancemaladie-info.fr")
		joined := strings.Join(parts, "")
		if len(joined) >= 6 {
			for _, tok := range tokens {
				if strings.HasPrefix(tok, joined) || strings.HasSuffix(tok, joined) {
					return true
				}
			}
		}
		return false
	}

	if slices.Contains(tokens, brand) {
		return true
	}

	// Pour les marques de 6 lettres et plus (ex: "chronopost", "colissimo", "boursobank"),
	// détecte uniquement les collages en début ou fin de segment (ex: "monchronopost.xyz"),
	// évitant ainsi les faux positifs au milieu d'un mot comme "fantaisie" pour "antai".
	if len(brand) >= 6 {
		for _, tok := range tokens {
			if strings.HasPrefix(tok, brand) || strings.HasSuffix(tok, brand) {
				return true
			}
		}
	}

	return false
}

func anyHostOfficial(hosts []string, officials []string) bool {
	for _, h := range hosts {
		if isOfficialHost(h, officials) {
			return true
		}
	}
	return false
}

func isKnownPhishingHost(host string, known map[string]bool) bool {
	if known[host] {
		return true
	}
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
	if slices.Contains(res.Reasons, reason) {
		return
	}
	res.Reasons = append(res.Reasons, reason)
}
