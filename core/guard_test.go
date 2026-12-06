package core

import (
	"go/parser"
	"go/token"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"just-a-guard/core/internal/analyzer"
	"just-a-guard/core/internal/session"
)

func TestGuardEndToEndScenarios(t *testing.T) {
	defer func() {
		_ = analyzer.ResetDefaultRules()
		_ = session.ResetDefaultRules()
	}()

	g, err := NewGuard(t.TempDir())
	if err != nil {
		t.Fatalf("NewGuard a échoué : %v", err)
	}

	// Scénario 1 : Message légitime hors appel -> Safe
	vSafe := g.AnalyzeIncomingMessage("38663", "Votre attestation est disponible sur https://ameli.fr")
	if vSafe.IsThreat() || vSafe.Level != LevelSafe {
		t.Errorf("Attendu LevelSafe, obtenu %v (%s)", vSafe.Level, vSafe.ReasonsJoined)
	}

	// Scénario 2 : Phishing Ameli -> Critical
	vPhish := g.AnalyzeIncomingMessage("0612345678", "Renouvelez votre carte vitale : https://ameli-carte-vitale.fr")
	if vPhish.Level != LevelCritical || len(vPhish.Reasons()) == 0 {
		t.Errorf("Attendu LevelCritical avec explications, obtenu %v", vPhish)
	}

	// Scénario 3 : Faux conseiller bancaire (Appel inconnu + App bancaire + OTP)
	callVerdict := g.UpdateCallState(true, true)
	if callVerdict.Level != LevelSafe {
		t.Errorf("Le simple début d'appel devrait être Safe, obtenu %v", callVerdict.Level)
	}

	bankVerdict := g.NotifySensitiveContext("com.boursorama.android.clients")
	if bankVerdict.Level != LevelCritical {
		t.Errorf("Ouverture banque pendant appel inconnu : attendu LevelCritical, obtenu %v", bankVerdict.Level)
	}

	otpVerdict := g.AnalyzeIncomingMessage("BANQUE", "Votre code de sécurité 3D-Secure est 998877.")
	if otpVerdict.Level != LevelCritical {
		t.Errorf("Réception OTP pendant appel inconnu : attendu LevelCritical, obtenu %v", otpVerdict.Level)
	}
}

func TestGuardSyncWithMockServer(t *testing.T) {
	defer func() {
		_ = analyzer.ResetDefaultRules()
		_ = session.ResetDefaultRules()
	}()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{
			"version": "2026.12.99",
			"analyzer": {
				"shorteners": ["t.ly"],
				"protected_brands": {"free": ["free.fr"]}
			},
			"session": {
				"sensitive_packages": ["fr.free.mobile"]
			}
		}`))
	}))
	defer srv.Close()

	g, err := NewGuardWithCustomUpdater(t.TempDir(), srv.URL, "")
	if err != nil {
		t.Fatalf("NewGuardWithCustomUpdater a échoué : %v", err)
	}

	ver, err := g.SyncDefinitions(5)
	if err != nil {
		t.Fatalf("SyncDefinitions a échoué : %v", err)
	}
	if ver != "2026.12.99" {
		t.Errorf("Version attendue 2026.12.99, obtenue %s", ver)
	}

	res := g.AnalyzeIncomingMessage("FREE", "Votre facture : https://free-mobile-facture.com")
	if res.Level != LevelCritical {
		t.Errorf("Attendu LevelCritical après mise à jour des règles, obtenu %v", res.Level)
	}
}

func TestGuardSaveUserRulesWithoutUpdater(t *testing.T) {
	defer func() {
		_ = analyzer.ResetDefaultRules()
		_ = session.ResetDefaultRules()
	}()

	// Initialisation en mémoire pure (sans dossier disque)
	g, err := NewGuard("")
	if err != nil {
		t.Fatalf("NewGuard(\"\") a échoué : %v", err)
	}

	userOverride := `{
		"analyzer": {
			"protected_brands": {
				"neobanque": ["neobanque.fr"]
			}
		},
		"session": {
			"sensitive_packages": ["fr.neobanque.app"]
		}
	}`

	if err := g.SaveUserRules(userOverride); err != nil {
		t.Fatalf("SaveUserRules a échoué : %v", err)
	}

	// Les règles de base (ex: ameli) doivent toujours être actives
	vBase := g.AnalyzeIncomingMessage("0600000000", "Alerte : https://ameli-remboursement.xyz")
	if vBase.Level != LevelCritical {
		t.Errorf("Les règles de base ont été écrasées par SaveUserRules, obtenu %v", vBase.Level)
	}

	// La nouvelle marque utilisateur doit être détectée
	vUserBrand := g.AnalyzeIncomingMessage("INFO", "Connexion : https://neobanque-alerte.com")
	if vUserBrand.Level != LevelCritical {
		t.Errorf("La marque utilisateur n'a pas été appliquée, obtenu %v", vUserBrand.Level)
	}

	// Le nouveau package sensible de session doit être actif
	g.UpdateCallState(true, true)
	vUserPkg := g.NotifySensitiveContext("fr.neobanque.app")
	if vUserPkg.Level != LevelCritical {
		t.Errorf("Le package sensible utilisateur n'a pas été appliqué à session, obtenu %v", vUserPkg.Level)
	}
}

// TestOfflineArchitectureIsolation garantit par analyse statique AST que les packages
// d'analyse (analyzer, session, rules) n'importent QUE des packages de calcul pur en mémoire,
// interdisant tout accès réseau, disque, processus ou dépendance externe.
func TestOfflineArchitectureIsolation(t *testing.T) {
	isolatedDirs := []string{
		filepath.Join("internal", "analyzer"),
		filepath.Join("internal", "session"),
		"rules",
	}

	// Liste blanche stricte : uniquement la stdlib pure (sans I/O, sans réseau, sans exec) et core/rules
	allowedImports := map[string]bool{
		"bytes":                   true,
		"embed":                   true,
		"encoding/json":           true,
		"errors":                  true,
		"fmt":                     true,
		"net/url":                 true, // Parsing syntaxique d'URL uniquement (aucune socket)
		"regexp":                  true,
		"slices":                  true,
		"sort":                    true,
		"strconv":                 true,
		"strings":                 true,
		"sync":                    true,
		"sync/atomic":             true,
		"time":                    true,
		"unicode":                 true,
		"unicode/utf8":            true,
		"just-a-guard/core/rules": true,
	}

	fset := token.NewFileSet()

	for _, dir := range isolatedDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("Impossible de lire le dossier %s : %v", dir, err)
		}

		for _, entry := range entries {
			name := entry.Name()
			if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}

			filePath := filepath.Join(dir, name)
			node, err := parser.ParseFile(fset, filePath, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatalf("Erreur parsing AST sur %s : %v", filePath, err)
			}

			for _, imp := range node.Imports {
				importPath := strings.Trim(imp.Path.Value, `"`)
				if !allowedImports[importPath] {
					t.Errorf("VIOLATION D'ARCHITECTURE : %s importe un package non autorisé hors-ligne : %q", filePath, importPath)
				}
			}
		}
	}
}
