package analyzer

import (
	"strings"
	"testing"
)

func TestAnalyzeMessage(t *testing.T) {
	// S'assurer que chaque exécution part des règles par défaut propres
	if err := ResetDefaultRules(); err != nil {
		t.Fatalf("Échec ResetDefaultRules : %v", err)
	}

	tests := []struct {
		name           string
		sender         string
		body           string
		expectedLevel  ThreatLevel
		expectedReason string
	}{
		// --- CAS LÉGITIMES (SAFE) ---
		{
			name:          "SMS amical simple sans lien",
			sender:        "0612345678",
			body:          "Salut, on se retrouve devant la gare à 18h ?",
			expectedLevel: LevelSafe,
		},
		{
			name:          "Notification officielle Ameli légitime",
			sender:        "38663",
			body:          "Assurance Maladie : votre décompte est disponible sur https://ameli.fr",
			expectedLevel: LevelSafe,
		},
		{
			name:          "Notification officielle Impots légitime",
			sender:        "DGFIP",
			body:          "Votre avis d'imposition est en ligne sur https://impots.gouv.fr",
			expectedLevel: LevelSafe,
		},
		{
			name:          "Absence de faux positif sur sous-chaîne (nescafe vs caf)",
			sender:        "NESCAFE",
			body:          "Découvrez nos nouvelles capsules sur https://nescafe.fr",
			expectedLevel: LevelSafe,
		},
		{
			name:          "Absence de faux positif sur sous-chaîne (fantaisie vs antai)",
			sender:        "BOUTIQUE",
			body:          "Nouvelle collection sur https://bijoux-fantaisie.fr",
			expectedLevel: LevelSafe,
		},

		// --- CAS SUSPECTS (WARNING) ---
		{
			name:           "Numéro 06 envoyant un lien quelconque",
			sender:         "06 98 76 54 32",
			body:           "Regarde les photos de hier : https://mon-album-photo.fr",
			expectedLevel:  LevelWarning,
			expectedReason: "numéro de mobile personnel",
		},
		{
			name:           "Numéro +337 avec urgence et lien",
			sender:         "+33711223344",
			body:           "Dernière chance avant suspension de votre dossier : https://verification-dossier.fr",
			expectedLevel:  LevelWarning,
			expectedReason: "sentiment d'urgence",
		},
		{
			name:           "Raccourcisseur d'URL bit.ly",
			sender:         "INFO",
			body:           "Votre colis est arrivé, suivez-le ici : https://bit.ly",
			expectedLevel:  LevelWarning,
			expectedReason: "raccourcisseur d'URL",
		},
		{
			name:           "Extension à risque (.xyz)",
			sender:         "LIVRAISON",
			body:           "Reprogrammation requise sur https://suivi-colis-express.xyz",
			expectedLevel:  LevelWarning,
			expectedReason: "extension inhabituelle",
		},

		// --- CAS CRITIQUES (CRITICAL) ---
		{
			name:           "Domaine sosie Ameli",
			sender:         "0612345678",
			body:           "Carte vitale à renouveler : https://ameli-renouvellement.fr",
			expectedLevel:  LevelCritical,
			expectedReason: "imite l'organisme « ameli »",
		},
		{
			name:           "Domaine nu sans http ni www (ameli-info.xyz)",
			sender:         "0612345678",
			body:           "Votre carte vitale expire demain, connectez-vous sur ameli-info.xyz",
			expectedLevel:  LevelCritical,
			expectedReason: "imite l'organisme « ameli »",
		},
		{
			name:           "Marque citée dans le texte avec lien non officiel générique",
			sender:         "INFO",
			body:           "Chronopost : votre colis est bloqué, reprogrammez sur https://suivi-livraison-express.com",
			expectedLevel:  LevelCritical,
			expectedReason: "mentionne « chronopost »",
		},
		{
			name:           "Domaine sosie ANTAI avec ponctuation finale",
			sender:         "ANTAI",
			body:           "Amende impayée : régularisez sur https://antai-amendes.com.",
			expectedLevel:  LevelCritical,
			expectedReason: "imite l'organisme « antai »",
		},
		{
			name:           "Attaque homoglyphe cyrillique (аmeli.fr avec 'а' cyrillique)",
			sender:         "38663",
			body:           "Connectez-vous sur https://xn--meli-43d.fr",
			expectedLevel:  LevelCritical,
			expectedReason: "homoglyphes IDN",
		},
		{
			name:           "Attaque Punycode explicite (xn--)",
			sender:         "BANQUE",
			body:           "Alerte sécurité : https://xn--impts-3ta.gouv.fr",
			expectedLevel:  LevelCritical,
			expectedReason: "homoglyphes IDN",
		},
		{
			name:           "Piège du arobase (Userinfo spoofing)",
			sender:         "AMELI",
			body:           "Accès direct : https://ameli.fr@://pirate-phishing.com",
			expectedLevel:  LevelCritical,
			expectedReason: "redirection trompeuse",
		},
		{
			name:           "Lien pointant vers une adresse IPv4 brute",
			sender:         "CHRONOPOST",
			body:           "Frais de livraison à régler : http://192.168.1.45/chronopost",
			expectedLevel:  LevelCritical,
			expectedReason: "adresse IP brute",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := AnalyzeMessage(tc.sender, tc.body)

			if got.Level != tc.expectedLevel {
				t.Errorf("Niveau obtenu = %v, attendu = %v (raisons : %v)", got.Level, tc.expectedLevel, got.Reasons)
			}

			if tc.expectedReason != "" {
				found := false
				for _, r := range got.Reasons {
					if strings.Contains(strings.ToLower(r), strings.ToLower(tc.expectedReason)) {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Raison attendue contenant %q non trouvée dans %v", tc.expectedReason, got.Reasons)
				}
			}

			if tc.expectedLevel == LevelSafe && len(got.Reasons) > 0 {
				t.Errorf("Un message Safe ne devrait avoir aucune raison d'alerte, obtenu : %v", got.Reasons)
			}
		})
	}
}

func TestDynamicRulesReloadAndUserMerge(t *testing.T) {
	defer func() {
		_ = ResetDefaultRules()
	}()

	remoteJSON := []byte(`{
		"version": "2026.12.99",
		"analyzer": {
			"shorteners": ["nouveau-raccourcisseur.io"],
			"risky_tlds": [".scam"],
			"protected_brands": {
				"vinted": ["vinted.fr"]
			},
			"urgency_keywords": ["paiement bloqué"],
			"known_phishing_domains": ["piege-total.org"]
		}
	}`)

	userJSON := []byte(`{
		"analyzer": {
			"protected_brands": {
				"mabanque": ["mabanque-officielle.fr"]
			}
		}
	}`)

	if err := ReloadRulesFromJSON(remoteJSON, userJSON); err != nil {
		t.Fatalf("ReloadRulesFromJSON a échoué : %v", err)
	}

	if CurrentRulesVersion() != "2026.12.99:user" {
		t.Errorf("Version attendue 2026.12.99:user, obtenue %s", CurrentRulesVersion())
	}

	resVinted := AnalyzeMessage("VINTED", "Votre vente est finalisée : https://vinted-paiement-securise.fr")
	if resVinted.Level != LevelCritical {
		t.Errorf("Attendu LevelCritical pour sosie Vinted, obtenu %v", resVinted.Level)
	}

	resBanque := AnalyzeMessage("ALERTE", "Connectez-vous sur https://mabanque-securite.com")
	if resBanque.Level != LevelCritical {
		t.Errorf("Attendu LevelCritical pour règle utilisateur mabanque, obtenu %v", resBanque.Level)
	}

	UpdateKnownPhishingDomains([]string{"piege-total.org"})
	resKnown := AnalyzeMessage("INFO", "Cliquez ici : https://piege-total.org")
	if resKnown.Level != LevelCritical {
		t.Errorf("Attendu LevelCritical pour domaine connu dans la liste noire, obtenu %v", resKnown.Level)
	}

	if err := ReloadRulesFromJSON([]byte(`{}`), nil); err == nil {
		t.Errorf("Un JSON vide aurait dû être rejeté")
	}
	if CurrentRulesVersion() != "2026.12.99:user" {
		t.Errorf("Les règles actives ont été écrasées malgré une erreur de chargement")
	}
}
