package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"just-a-guard/core/internal/analyzer"
	"just-a-guard/core/internal/session"
)

func TestUpdaterSyncAndOfflineCache(t *testing.T) {
	defer func() {
		_ = analyzer.ResetDefaultRules()
		_ = session.ResetDefaultRules()
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/rules.json", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "just-a-guard-updater/1.0" {
			t.Errorf("User-Agent inattendu : %s", r.Header.Get("User-Agent"))
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"version": "2026.12.50",
			"analyzer": {
				"shorteners": ["short.test"],
				"risky_tlds": [".phish"],
				"protected_brands": {
					"orange": ["orange.fr"]
				},
				"urgency_keywords": ["ligne suspendue"],
				"safe_root_domains": ["google.com", "github.io"]
			},
			"session": {
				"post_call_cooldown_seconds": 180,
				"otp_burst_window_seconds": 120,
				"otp_burst_threshold": 2,
				"sensitive_packages": ["com.test.bank"],
				"sensitive_domains": ["testbank.fr"],
				"otp_keywords": ["code secret"]
			}
		}`))
	})

	mux.HandleFunc("/feed.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`# Commentaire ignoré
https://arnaque-colis-2026.com
http://faux-support.net
https://google.com
evil-phishing.github.io`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	tempDir := t.TempDir()
	up, err := New(Config{
		StorageDir:   tempDir,
		RulesURL:     server.URL + "/rules.json",
		PhishFeedURL: server.URL + "/feed.txt",
		HTTPClient:   server.Client(),
	})
	if err != nil {
		t.Fatalf("New() a échoué : %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	report, err := up.Sync(ctx)
	if err != nil {
		t.Fatalf("Sync() a échoué : %v", err)
	}

	if report.RulesVersion != "2026.12.50" {
		t.Errorf("Version attendue 2026.12.50, obtenue %s", report.RulesVersion)
	}
	if !report.RulesUpdated {
		t.Error("RulesUpdated aurait dû être true lors de la première synchronisation")
	}
	if report.PhishingDomainsCnt != 3 {
		t.Errorf("Attendu 3 domaines phishing extraits (google.com filtré), obtenu %d", report.PhishingDomainsCnt)
	}

	resOrange := analyzer.AnalyzeMessage("ORANGE", "Facture impayée : https://orange-espace-client.com")
	if resOrange.Level != analyzer.LevelCritical {
		t.Errorf("Attendu LevelCritical pour sosie Orange, obtenu %v", resOrange.Level)
	}

	resFeed := analyzer.AnalyzeMessage("INFO", "Suivi : https://arnaque-colis-2026.com")
	if resFeed.Level != analyzer.LevelCritical {
		t.Errorf("Attendu LevelCritical pour domaine du flux phishing, obtenu %v", resFeed.Level)
	}

	resSubdomain := analyzer.AnalyzeMessage("INFO", "Connexion : evil-phishing.github.io")
	if resSubdomain.Level != analyzer.LevelCritical {
		t.Errorf("Attendu LevelCritical pour sous-domaine malveillant github.io, obtenu %v", resSubdomain.Level)
	}

	resSafeRoot := analyzer.AnalyzeMessage("INFO", "Document partagé : https://google.com")
	if resSafeRoot.Level != analyzer.LevelSafe {
		t.Errorf("Attendu LevelSafe pour google.com légitime, obtenu %v (raisons: %v)", resSafeRoot.Level, resSafeRoot.Reasons)
	}

	_ = analyzer.ResetDefaultRules()
	_ = session.ResetDefaultRules()

	if err := up.LoadCachedRules(); err != nil {
		t.Fatalf("LoadCachedRules() a échoué : %v", err)
	}

	if analyzer.CurrentRulesVersion() != "2026.12.50" {
		t.Errorf("Le cache disque n'a pas restauré la version 2026.12.50 (obtenu %s)", analyzer.CurrentRulesVersion())
	}

	resOfflineFeed := analyzer.AnalyzeMessage("INFO", "Suivi : https://faux-support.net")
	if resOfflineFeed.Level != analyzer.LevelCritical {
		t.Errorf("Attendu LevelCritical après rechargement cache phishing hors-ligne, obtenu %v", resOfflineFeed.Level)
	}
}

func TestUpdaterRejectsCorruptedRemoteData(t *testing.T) {
	defer func() {
		_ = analyzer.ResetDefaultRules()
		_ = session.ResetDefaultRules()
	}()
	initialVersion := analyzer.CurrentRulesVersion()

	badServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("<html><body>502 Bad Gateway</body></html>"))
	}))
	defer badServer.Close()

	up, err := New(Config{
		StorageDir:   t.TempDir(),
		RulesURL:     badServer.URL,
		PhishFeedURL: "",
		HTTPClient:   badServer.Client(),
	})
	if err != nil {
		t.Fatalf("New() a échoué : %v", err)
	}

	if _, err := up.Sync(context.Background()); err == nil {
		t.Errorf("Sync() aurait dû rejeter une réponse HTML invalide")
	}

	if analyzer.CurrentRulesVersion() != initialVersion {
		t.Errorf("Les règles actives ont été altérées malgré l'échec de Sync")
	}
}

func TestSaveUserRulesValidatesBeforeWriting(t *testing.T) {
	defer func() {
		_ = analyzer.ResetDefaultRules()
		_ = session.ResetDefaultRules()
	}()

	tempDir := t.TempDir()
	up, err := New(Config{
		StorageDir: tempDir,
	})
	if err != nil {
		t.Fatalf("New() a échoué : %v", err)
	}

	if err := up.SaveUserRules([]byte(`{json_corrompu`)); err == nil {
		t.Fatal("SaveUserRules() aurait dû rejeter un JSON invalide")
	}

	userPath := filepath.Join(tempDir, userRulesFile)
	if _, err := os.Stat(userPath); !os.IsNotExist(err) {
		t.Error("SaveUserRules() ne doit pas écrire sur disque si la validation échoue")
	}

	validUserJSON := []byte(`{
		"analyzer": {
			"protected_brands": {
				"mabancaperso": ["mabancaperso.fr"]
			}
		}
	}`)
	if err := up.SaveUserRules(validUserJSON); err != nil {
		t.Fatalf("SaveUserRules() a échoué sur un JSON valide : %v", err)
	}

	res := analyzer.AnalyzeMessage("BANQUE", "Connexion : https://mabancaperso-securite.xyz")
	if res.Level != analyzer.LevelCritical {
		t.Errorf("La règle utilisateur aurait dû déclencher LevelCritical, obtenu %v", res.Level)
	}
}

func TestUpdaterMultiFeedsPartialFailure(t *testing.T) {
	defer func() {
		_ = analyzer.ResetDefaultRules()
		_ = session.ResetDefaultRules()
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/rules.json", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{
			"version": "2026.12.51",
			"analyzer": {
				"shorteners": ["bit.ly"],
				"protected_brands": {"ameli": ["ameli.fr"]}
			},
			"session": {
				"sensitive_domains": ["ameli.fr"]
			}
		}`))
	})
	mux.HandleFunc("/feed-ok.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("https://phish-un.org"))
	})
	mux.HandleFunc("/feed-ko.txt", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	up, err := New(Config{
		StorageDir:    t.TempDir(),
		RulesURL:      server.URL + "/rules.json",
		PhishFeedURLs: []string{server.URL + "/feed-ok.txt", server.URL + "/feed-ko.txt"},
		HTTPClient:    server.Client(),
	})
	if err != nil {
		t.Fatalf("New() a échoué : %v", err)
	}

	report, err := up.Sync(context.Background())
	if err != nil {
		t.Fatalf("Sync() ne devrait pas échouer si un feed sur deux répond : %v", err)
	}

	if report.PhishingDomainsCnt != 1 {
		t.Errorf("Attendu 1 domaine extrait du feed valide, obtenu %d", report.PhishingDomainsCnt)
	}
	if len(report.FeedErrors) != 1 {
		t.Errorf("Attendu 1 erreur enregistrée dans FeedErrors, obtenu %d", len(report.FeedErrors))
	}
}
