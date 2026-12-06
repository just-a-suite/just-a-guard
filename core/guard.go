package core

import (
	"context"
	"slices"
	"strings"
	"time"

	"just-a-guard/core/internal/analyzer"
	"just-a-guard/core/internal/session"
	"just-a-guard/core/internal/updater"
	"just-a-guard/core/rules"
)

// Guard est la façade publique unique exposée aux clients Android (gomobile), Desktop et CLI.
type Guard struct {
	tracker *session.Tracker
	updater *updater.Updater
}

// NewGuard initialise le bouclier local et charge immédiatement les définitions en cache sur disque (100 % hors-ligne).
// storageDir correspond au répertoire privé de l'application (ex: context.filesDir sur Android).
func NewGuard(storageDir string) (*Guard, error) {
	g := &Guard{
		tracker: session.NewTracker(),
	}

	if strings.TrimSpace(storageDir) != "" {
		up, err := updater.New(updater.Config{
			StorageDir: storageDir,
		})
		if err != nil {
			return nil, err
		}
		g.updater = up
		// Chargement silencieux du cache disque s'il existe
		_ = up.LoadCachedRules()
	}

	return g, nil
}

// NewGuardWithCustomUpdater permet d'injecter une configuration personnalisée (utile pour les tests ou URLs miroirs).
func NewGuardWithCustomUpdater(storageDir, rulesURL, phishFeedURL string) (*Guard, error) {
	up, err := updater.New(updater.Config{
		StorageDir:   storageDir,
		RulesURL:     rulesURL,
		PhishFeedURL: phishFeedURL,
	})
	if err != nil {
		return nil, err
	}
	_ = up.LoadCachedRules()

	return &Guard{
		tracker: session.NewTracker(),
		updater: up,
	}, nil
}

// AnalyzeIncomingMessage inspecte un SMS, une notification ou un message reçu en combinant :
// 1. L'analyse statique/sémantique des liens et du texte (analyzer)
// 2. La corrélation contextuelle avec un éventuel appel en cours (session / OTP)
// Aucune donnée ne quitte la RAM.
func (g *Guard) AnalyzeIncomingMessage(sender, body string) *Verdict {
	staticRes := analyzer.AnalyzeMessage(sender, body)
	sessionAlert := g.tracker.ObserveIncomingMessage(body)

	finalLevel := int(staticRes.Level)
	if int(sessionAlert.Level) > finalLevel {
		finalLevel = int(sessionAlert.Level)
	}

	allReasons := make([]string, 0, len(staticRes.Reasons)+len(sessionAlert.Reasons))
	for _, r := range staticRes.Reasons {
		if !slices.Contains(allReasons, r) {
			allReasons = append(allReasons, r)
		}
	}
	for _, r := range sessionAlert.Reasons {
		if !slices.Contains(allReasons, r) {
			allReasons = append(allReasons, r)
		}
	}

	return &Verdict{
		Level:         finalLevel,
		ReasonsJoined: strings.Join(allReasons, "\n"),
		RulesVersion:  analyzer.CurrentRulesVersion(),
	}
}

// UpdateCallState notifie le moteur d'un changement d'état d'appel téléphonique ou VoIP.
func (g *Guard) UpdateCallState(inCall bool, isUnknownContact bool) *Verdict {
	alert := g.tracker.UpdateCallState(inCall, isUnknownContact)
	return &Verdict{
		Level:         int(alert.Level),
		ReasonsJoined: strings.Join(alert.Reasons, "\n"),
		RulesVersion:  analyzer.CurrentRulesVersion(),
	}
}

// NotifySensitiveContext notifie le moteur qu'une application (package Android) ou un domaine web passe au premier plan.
func (g *Guard) NotifySensitiveContext(targetIdentifier string) *Verdict {
	alert := g.tracker.NotifySensitiveContext(targetIdentifier)
	return &Verdict{
		Level:         int(alert.Level),
		ReasonsJoined: strings.Join(alert.Reasons, "\n"),
		RulesVersion:  analyzer.CurrentRulesVersion(),
	}
}

// SaveUserRules enregistre des règles personnalisées (JSON) et les active immédiatement dans analyzer et session.
func (g *Guard) SaveUserRules(userJSON string) error {
	if g.updater == nil {
		unified, err := rules.ParseUnified(rules.DefaultJSON(), []byte(userJSON))
		if err != nil {
			return err
		}
		analyzer.ApplySpec(unified.Version, unified.Analyzer)
		session.ApplySpec(unified.Version, unified.Session)
		return nil
	}
	return g.updater.SaveUserRules([]byte(userJSON))
}

// ResetUserRules supprime les règles personnalisées de l'utilisateur et restaure les règles de base.
func (g *Guard) ResetUserRules() error {
	if g.updater == nil {
		if err := analyzer.ResetDefaultRules(); err != nil {
			return err
		}
		return session.ResetDefaultRules()
	}
	return g.updater.ResetUserRules()
}

// SyncDefinitions met à jour les listes de menaces publiques en arrière-plan (seule méthode utilisant le réseau).
// Retourne la version des règles actives après synchronisation.
func (g *Guard) SyncDefinitions(timeoutSeconds int) (string, error) {
	if g.updater == nil {
		return analyzer.CurrentRulesVersion(), nil
	}
	if timeoutSeconds <= 0 {
		timeoutSeconds = 15
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Duration(timeoutSeconds)*time.Second)
	defer cancel()

	report, err := g.updater.Sync(ctx)
	if err != nil {
		return analyzer.CurrentRulesVersion(), err
	}
	return report.RulesVersion, nil
}

// CurrentRulesVersion retourne la version des définitions chargées en mémoire.
func (g *Guard) CurrentRulesVersion() string {
	return analyzer.CurrentRulesVersion()
}

// SetRulesChannel permet de choisir le canal de mise à jour des règles ("main" pour stable, "dev" pour bêta).
func (g *Guard) SetRulesChannel(channel string) {
	if g.updater != nil {
		g.updater.SetChannel(channel)
	}
}
