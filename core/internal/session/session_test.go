package session

import (
	"testing"
	"time"
)

func TestSessionTrackerScenarios(t *testing.T) {
	if err := ResetDefaultRules(); err != nil {
		t.Fatalf("Échec ResetDefaultRules : %v", err)
	}

	t.Run("Appel avec un contact connu + ouverture banque = Safe", func(t *testing.T) {
		tr := NewTracker()
		tr.UpdateCallState(true, false) // Contact connu

		alert := tr.NotifySensitiveContext("com.boursorama.android.clients")
		if alert.Level != LevelSafe {
			t.Errorf("Attendu LevelSafe pour un contact connu, obtenu %v", alert.Level)
		}
	})

	t.Run("Appel inconnu + ouverture application bancaire = Critical", func(t *testing.T) {
		tr := NewTracker()
		tr.UpdateCallState(true, true) // Appel inconnu actif

		alert := tr.NotifySensitiveContext("com.boursorama.android.clients")
		if alert.Level != LevelCritical {
			t.Errorf("Attendu LevelCritical, obtenu %v", alert.Level)
		}
	})

	t.Run("Banque déjà ouverte puis appel inconnu décroché = Critical", func(t *testing.T) {
		tr := NewTracker()
		tr.NotifySensitiveContext("mabanque.bnpparibas")

		alert := tr.UpdateCallState(true, true)
		if alert.Level != LevelCritical {
			t.Errorf("Attendu LevelCritical lors du décroché sur page sensible, obtenu %v", alert.Level)
		}
	})

	t.Run("Rémanence post-appel (cooldown) : raccroche puis ouvre la banque 30s après = Critical", func(t *testing.T) {
		currentTime := time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC)
		tr := NewTracker()
		tr.nowFunc = func() time.Time { return currentTime }

		// Appel inconnu démarré puis raccroché
		tr.UpdateCallState(true, true)
		tr.UpdateCallState(false, true)

		// 30 secondes plus tard (< 120s de cooldown), ouverture de l'app bancaire
		currentTime = currentTime.Add(30 * time.Second)
		alert := tr.NotifySensitiveContext("fr.creditagricole.androidapp")
		if alert.Level != LevelCritical {
			t.Errorf("Attendu LevelCritical pendant le cooldown post-appel, obtenu %v", alert.Level)
		}

		// 5 minutes plus tard (> 120s de cooldown), retour à la normale
		currentTime = currentTime.Add(5 * time.Minute)
		alertAfter := tr.NotifySensitiveContext("fr.creditagricole.androidapp")
		if alertAfter.Level != LevelSafe {
			t.Errorf("Attendu LevelSafe après expiration du cooldown, obtenu %v", alertAfter.Level)
		}
	})

	t.Run("Réception code OTP pendant appel inconnu = Critical", func(t *testing.T) {
		tr := NewTracker()
		tr.UpdateCallState(true, true)

		alert := tr.ObserveIncomingMessage("Votre code de sécurité 3D-Secure est 849201. Ne le communiquez jamais.")
		if alert.Level != LevelCritical {
			t.Errorf("Attendu LevelCritical pour OTP pendant appel inconnu, obtenu %v", alert.Level)
		}
	})

	t.Run("Rafale de codes OTP hors appel = Warning", func(t *testing.T) {
		currentTime := time.Date(2026, 12, 2, 11, 0, 0, 0, time.UTC)
		tr := NewTracker()
		tr.nowFunc = func() time.Time { return currentTime }

		// 1er code OTP -> Safe
		a1 := tr.ObserveIncomingMessage("Votre code de validation est 112233.")
		if a1.Level != LevelSafe {
			t.Errorf("Un seul OTP hors appel devrait être Safe, obtenu %v", a1.Level)
		}

		// 2ème code OTP 45 secondes plus tard -> Warning
		currentTime = currentTime.Add(45 * time.Second)
		a2 := tr.ObserveIncomingMessage("Votre code de sécurité est 445566.")
		if a2.Level != LevelWarning {
			t.Errorf("Attendu LevelWarning sur rafale OTP, obtenu %v", a2.Level)
		}
	})

	t.Run("Absence de faux positif sur domaines courts et mots proches OTP", func(t *testing.T) {
		tr := NewTracker()
		tr.UpdateCallState(true, true)

		// "trafic.fr" ne doit pas matcher le domaine bancaire court "cic.fr"
		if alert := tr.NotifySensitiveContext("trafic.fr"); alert.Level != LevelSafe {
			t.Errorf("Faux positif sur trafic.fr (vs cic.fr), obtenu %v", alert.Level)
		}

		// Titre de fenêtre Desktop légitime contenant un vrai domaine bancaire
		if alert := tr.NotifySensitiveContext("Espace Client — particuliers.sg.fr - Mozilla Firefox"); alert.Level != LevelCritical {
			t.Errorf("Attendu LevelCritical sur titre de fenêtre Desktop contenant particuliers.sg.fr, obtenu %v", alert.Level)
		}

		// "laptop" ne doit pas matcher le mot-clé "otp"
		if alert := tr.ObserveIncomingMessage("Ton nouveau laptop est prêt."); alert.Level != LevelSafe {
			t.Errorf("Faux positif sur 'laptop' (vs 'otp'), obtenu %v", alert.Level)
		}
	})
}

func TestSessionDynamicReload(t *testing.T) {
	defer func() {
		_ = ResetDefaultRules()
	}()

	customJSON := []byte(`{
		"version": "2026.12.88",
		"session": {
			"post_call_cooldown_seconds": 60,
			"otp_burst_window_seconds": 120,
			"otp_burst_threshold": 2,
			"sensitive_packages": ["com.custom.vault"],
			"sensitive_domains": ["mon-coffre-fort.fr"],
			"otp_keywords": ["jeton secret"]
		}
	}`)

	if err := ReloadRulesFromJSON(customJSON, nil); err != nil {
		t.Fatalf("ReloadRulesFromJSON a échoué : %v", err)
	}

	if CurrentRulesVersion() != "2026.12.88" {
		t.Errorf("Version attendue 2026.12.88, obtenue %s", CurrentRulesVersion())
	}

	tr := NewTracker()
	tr.UpdateCallState(true, true)

	alert := tr.NotifySensitiveContext("com.custom.vault")
	if alert.Level != LevelCritical {
		t.Errorf("La nouvelle application sensible dynamique n'a pas déclenché LevelCritical")
	}
}
