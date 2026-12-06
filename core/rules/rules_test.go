package rules

import (
	"slices"
	"strings"
	"testing"
)

func TestEmbeddedDefaultRulesIntegrity(t *testing.T) {
	raw := DefaultJSON()
	if len(raw) == 0 {
		t.Fatal("DefaultJSON() est vide")
	}

	parsed, err := ParseUnified(raw, nil)
	if err != nil {
		t.Fatalf("Le fichier embarqué default_rules.json est invalide : %v", err)
	}

	if parsed.Version == "" {
		t.Error("La version de default_rules.json ne doit pas être vide")
	}
	if len(parsed.Analyzer.ProtectedBrands) == 0 {
		t.Error("Analyzer.ProtectedBrands ne doit pas être vide")
	}
	if len(parsed.Analyzer.Shorteners) == 0 {
		t.Error("Analyzer.Shorteners ne doit pas être vide")
	}
	if len(parsed.Session.SensitivePackages) == 0 {
		t.Error("Session.SensitivePackages ne doit pas être vide")
	}
	if len(parsed.Session.OTPKeywords) == 0 {
		t.Error("Session.OTPKeywords ne doit pas être vide")
	}

	// Vérifie que tous les TLD du fichier par défaut commencent bien par un point
	for _, tld := range parsed.Analyzer.RiskyTLDs {
		if !strings.HasPrefix(tld, ".") {
			t.Errorf("Le TLD %q doit commencer par un point", tld)
		}
	}
}

func TestParseUnifiedAndUserMerge(t *testing.T) {
	userOverride := []byte(`{
		"analyzer": {
			"shorteners": ["custom.short", "https://bit.ly"],
			"risky_tlds": ["cfd", ".XYZ"],
			"protected_brands": {
				"  MaBanque  ": ["https://mabanque.fr"],
				"AMELI": ["ameli.fr", "nouveau-ameli.fr"]
			},
			"urgency_keywords": ["  Échec de Livraison  "]
		},
		"session": {
			"post_call_cooldown_seconds": 300,
			"sensitive_packages": ["  COM.MaBanque.App  "],
			"sensitive_domains": ["https://mabanque.fr"]
		}
	}`)

	merged, err := ParseUnified(DefaultJSON(), userOverride)
	if err != nil {
		t.Fatalf("ParseUnified avec surcharge utilisateur a échoué : %v", err)
	}

	// Vérifie la conservation et la fusion sans doublon sur une marque existante
	ameliDomains, ok := merged.Analyzer.ProtectedBrands["ameli"]
	if !ok {
		t.Fatal("La marque de base 'ameli' a disparu après la fusion")
	}
	if !slices.Contains(ameliDomains, "nouveau-ameli.fr") {
		t.Error("Le domaine utilisateur 'nouveau-ameli.fr' n'a pas été ajouté à 'ameli'")
	}
	if countOccurrences(ameliDomains, "ameli.fr") != 1 {
		t.Error("Le domaine 'ameli.fr' a été dupliqué lors de la fusion")
	}

	// Vérifie la normalisation de la marque utilisateur et de son domaine
	mbDomains, ok := merged.Analyzer.ProtectedBrands["mabanque"]
	if !ok {
		t.Fatal("La marque utilisateur 'mabanque' n'a pas été normalisée et fusionnée")
	}
	if !slices.Contains(mbDomains, "mabanque.fr") {
		t.Errorf("Le domaine utilisateur aurait dû être nettoyé en 'mabanque.fr', obtenu : %v", mbDomains)
	}

	// Vérifie le dédoublonnage et le nettoyage des shorteners et TLD
	if countOccurrences(merged.Analyzer.Shorteners, "bit.ly") != 1 {
		t.Error("Le raccourcisseur 'bit.ly' aurait dû être nettoyé et dédoublonné")
	}
	if !slices.Contains(merged.Analyzer.RiskyTLDs, ".cfd") {
		t.Error("Le TLD 'cfd' aurait dû être normalisé en '.cfd'")
	}
	if countOccurrences(merged.Analyzer.RiskyTLDs, ".xyz") != 1 {
		t.Error("Le TLD '.XYZ' aurait dû être normalisé et dédoublonné")
	}

	// Vérifie la fusion Session
	if merged.Session.PostCallCooldownSeconds != 300 {
		t.Errorf("Cooldown attendu = 300, obtenu = %d", merged.Session.PostCallCooldownSeconds)
	}
	if !slices.Contains(merged.Session.SensitivePackages, "com.mabanque.app") {
		t.Error("Le package utilisateur 'com.mabanque.app' n'a pas été normalisé et ajouté")
	}
	if !slices.Contains(merged.Session.SensitiveDomains, "mabanque.fr") {
		t.Error("Le domaine sensible 'mabanque.fr' n'a pas été nettoyé et ajouté")
	}
}

func TestParseUnifiedRejectsInvalidJSON(t *testing.T) {
	if _, err := ParseUnified([]byte(`{invalide`), nil); err == nil {
		t.Error("Un JSON syntaxiquement invalide aurait dû être rejeté")
	}

	if _, err := ParseUnified([]byte(`{"version": "1.0"}`), nil); err == nil {
		t.Error("Un JSON sans aucune règle active aurait dû être rejeté")
	}

	if _, err := ParseUnified(DefaultJSON(), []byte(`{invalide`)); err == nil {
		t.Error("Une surcharge utilisateur invalide aurait dû être rejetée")
	}
}

func TestValidateUserRules(t *testing.T) {
	// 1. Cas valide complet
	valid := []byte(`{
		"analyzer": {
			"protected_brands": {
				"MaBanque": ["https://mabanque.fr"]
			},
			"shorteners": ["short.ly"]
		},
		"session": {
			"post_call_cooldown_seconds": 180,
			"sensitive_packages": ["com.mabanque.app"]
		}
	}`)
	spec, err := ValidateUserRules(valid)
	if err != nil {
		t.Fatalf("ValidateUserRules() a rejeté un fichier valide : %v", err)
	}
	if !slices.Contains(spec.Analyzer.ProtectedBrands["mabanque"], "mabanque.fr") {
		t.Errorf("ValidateUserRules() n'a pas normalisé la marque et son domaine : %v", spec.Analyzer.ProtectedBrands)
	}

	// 2. Fichier vide
	if _, err := ValidateUserRules([]byte("   ")); err == nil {
		t.Error("ValidateUserRules() aurait dû rejeter un fichier vide")
	}

	// 3. Champ inconnu / faute de frappe ("protected_brand" au singulier)
	unknownField := []byte(`{
		"analyzer": {
			"protected_brand": {
				"mabanque": ["mabanque.fr"]
			}
		}
	}`)
	if _, err := ValidateUserRules(unknownField); err == nil {
		t.Error("ValidateUserRules() aurait dû rejeter un champ JSON inconnu")
	}

	// 4. Marque sans domaine valide
	emptyBrandDomains := []byte(`{
		"analyzer": {
			"protected_brands": {
				"mabanque": ["   "]
			}
		}
	}`)
	if _, err := ValidateUserRules(emptyBrandDomains); err == nil {
		t.Error("ValidateUserRules() aurait dû rejeter une marque sans domaine officiel valide")
	}

	// 5. Valeur négative dans session
	negativeCooldown := []byte(`{
		"session": {
			"post_call_cooldown_seconds": -10
		}
	}`)
	if _, err := ValidateUserRules(negativeCooldown); err == nil {
		t.Error("ValidateUserRules() aurait dû rejeter une durée négative")
	}
}

func TestNormalizeText(t *testing.T) {
	input := "  Événement : Dernière Chançe à l'Hôpital ! Ça coûte 10€ pour ma sœur.  "
	expected := "evenement : derniere chance a l'hopital ! ca coute 10€ pour ma soeur."

	if got := NormalizeText(input); got != expected {
		t.Errorf("NormalizeText() = %q, attendu %q", got, expected)
	}
}

func TestContainsWord(t *testing.T) {
	tests := []struct {
		name     string
		text     string
		term     string
		expected bool
	}{
		{
			name:     "Marque courte isolée",
			text:     NormalizeText("Votre dossier CAF a été mis à jour."),
			term:     "caf",
			expected: true,
		},
		{
			name:     "Faux positif dans un mot plus long (café)",
			text:     NormalizeText("On se retrouve au café à 14h ?"),
			term:     "caf",
			expected: false,
		},
		{
			name:     "Faux positif dans un mot plus long (freelance)",
			text:     NormalizeText("Je cherche un développeur freelance."),
			term:     "free",
			expected: false,
		},
		{
			name:     "Marque encadrée par de la ponctuation",
			text:     NormalizeText("[URGENT] Chronopost: votre colis est bloqué."),
			term:     "chronopost",
			expected: true,
		},
		{
			name:     "Expression multi-mots",
			text:     NormalizeText("Votre carte vitale arrive à expiration."),
			term:     "carte vitale",
			expected: true,
		},
		{
			name:     "Terme vide",
			text:     "texte quelconque",
			term:     "",
			expected: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := ContainsWord(tc.text, tc.term); got != tc.expected {
				t.Errorf("ContainsWord(%q, %q) = %v, attendu %v", tc.text, tc.term, got, tc.expected)
			}
		})
	}
}

func countOccurrences(slice []string, target string) int {
	count := 0
	for _, v := range slice {
		if v == target {
			count++
		}
	}
	return count
}
