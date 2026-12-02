package updater

import (
	"context"
	"net/http"
	"net/http/httptest"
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
				"urgency_keywords": ["ligne suspendue"]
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
		_, _ = w.Write([]byte("# Commentaire ignoré\nhttps://arnaque-colis-2026.com\nhttp://faux-support.net\n"))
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
	if report.PhishingDomainsCnt != 2 {
		t.Errorf("Attendu 2 domaines phishing extraits, obtenu %d", report.PhishingDomainsCnt)
	}

	resOrange := analyzer.AnalyzeMessage("ORANGE", "Facture impayée : https://orange-espace-client.com")
	if resOrange.Level != analyzer.LevelCritical {
		t.Errorf("Attendu LevelCritical pour sosie Orange, obtenu %v", resOrange.Level)
	}

	resFeed := analyzer.AnalyzeMessage("INFO", "Suivi : https://arnaque-colis-2026.com")
	if resFeed.Level != analyzer.LevelCritical {
		t.Errorf("Attendu LevelCritical pour domaine du flux phishing, obtenu %v", resFeed.Level)
	}

	_ = analyzer.ResetDefaultRules()
	_ = session.ResetDefaultRules()

	if err := up.LoadCachedRules(); err != nil {
		t.Fatalf("LoadCachedRules() a échoué : %v", err)
	}

	if analyzer.CurrentRulesVersion() != "2026.12.50" {
		t.Errorf("Le cache disque n'a pas restauré la version 2026.12.50 (obtenu %s)", analyzer.CurrentRulesVersion())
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
