package rules

import (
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
}

func TestParseUnifiedAndUserMerge(t *testing.T) {
	userOverride := []byte(`{
		"analyzer": {
			"shorteners": ["custom.short"],
			"protected_brands": {
				"mabanque": ["mabanque.fr"]
			}
		},
		"session": {
			"post_call_cooldown_seconds": 300,
			"sensitive_packages": ["com.mabanque.app"]
		}
	}`)

	merged, err := ParseUnified(DefaultJSON(), userOverride)
	if err != nil {
		t.Fatalf("ParseUnified avec surcharge utilisateur a échoué : %v", err)
	}

	// Vérifie que les règles de base sont conservées
	if _, ok := merged.Analyzer.ProtectedBrands["ameli"]; !ok {
		t.Error("La marque de base 'ameli' a disparu après la fusion")
	}

	// Vérifie que les règles utilisateur sont ajoutées
	if _, ok := merged.Analyzer.ProtectedBrands["mabanque"]; !ok {
		t.Error("La marque utilisateur 'mabanque' n'a pas été fusionnée")
	}
	if merged.Session.PostCallCooldownSeconds != 300 {
		t.Errorf("Cooldown attendu = 300, obtenu = %d", merged.Session.PostCallCooldownSeconds)
	}

	foundCustomPkg := false
	for _, pkg := range merged.Session.SensitivePackages {
		if pkg == "com.mabanque.app" {
			foundCustomPkg = true
			break
		}
	}
	if !foundCustomPkg {
		t.Error("Le package utilisateur 'com.mabanque.app' n'a pas été ajouté")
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

func TestNormalizeText(t *testing.T) {
	input := "Événement : Dernière Chançe à l'Hôpital ! Ça coûte 10€."
	expected := "evenement : derniere chance a l'hopital ! ca coute 10€."

	if got := NormalizeText(input); got != expected {
		t.Errorf("NormalizeText() = %q, attendu %q", got, expected)
	}
}
