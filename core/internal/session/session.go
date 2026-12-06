package session

import (
	"strings"
	"sync"
	"time"
	"unicode"

	"just-a-guard/core/rules"
)

type ThreatLevel int

const (
	LevelSafe ThreatLevel = iota
	LevelWarning
	LevelCritical
)

type Alert struct {
	Level   ThreatLevel
	Reasons []string
}

// Tracker est une machine à états temporelle 100 % hors-ligne qui corrèle
// les communications en cours et les actions sensibles.
type Tracker struct {
	mu              sync.Mutex
	inUnknownCall   bool
	lastCallEndedAt time.Time
	activeContext   string
	recentOTPTimes  []time.Time
	nowFunc         func() time.Time // Permet d'injecter une horloge simulée dans les tests
}

// NewTracker initialise une nouvelle session de surveillance contextuelle.
func NewTracker() *Tracker {
	return &Tracker{
		nowFunc: time.Now,
	}
}

// UpdateCallState met à jour l'état d'une communication vocale ou visio.
// isUnknownContact doit être true si l'interlocuteur n'est pas dans le répertoire de l'utilisateur.
func (t *Tracker) UpdateCallState(inCall bool, isUnknownContact bool) Alert {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.nowFunc()
	asr := activeSessionRules.Load()

	if inCall {
		if isUnknownContact {
			t.inUnknownCall = true
			// Si l'utilisateur était DÉJÀ sur une app/page bancaire au moment où il décroche
			if t.activeContext != "" && asr != nil && isSensitiveTarget(t.activeContext, asr) {
				return Alert{
					Level:   LevelCritical,
					Reasons: []string{"Appel avec un numéro inconnu alors qu'une application ou page sensible est ouverte. Ne suivez aucune instruction de virement ou de validation."},
				}
			}
		} else {
			// Appel avec un contact connu : situation sûre, on réinitialise l'état et tout cooldown résiduel
			t.inUnknownCall = false
			t.lastCallEndedAt = time.Time{}
		}
		return Alert{Level: LevelSafe}
	}

	// Fin de l'appel inconnu : on démarre la fenêtre de rémanence (cooldown)
	if t.inUnknownCall {
		t.inUnknownCall = false
		t.lastCallEndedAt = now
	}

	return Alert{Level: LevelSafe}
}

// NotifySensitiveContext est appelé lorsqu'une application passe au premier plan (Android)
// ou lorsqu'une fenêtre/domaine actif change (Desktop).
func (t *Tracker) NotifySensitiveContext(targetIdentifier string) Alert {
	t.mu.Lock()
	defer t.mu.Unlock()

	cleanTarget := strings.ToLower(strings.TrimSpace(targetIdentifier))
	t.activeContext = cleanTarget

	asr := activeSessionRules.Load()
	if asr == nil || cleanTarget == "" {
		return Alert{Level: LevelSafe}
	}

	if !isSensitiveTarget(cleanTarget, asr) {
		return Alert{Level: LevelSafe}
	}

	if t.isHighRiskCallWindow(asr) {
		return Alert{
			Level:   LevelCritical,
			Reasons: []string{"Ouverture d'un espace bancaire ou sensible pendant (ou juste après) un appel avec un inconnu. Risque élevé d'arnaque au faux conseiller."},
		}
	}

	return Alert{Level: LevelSafe}
}

// ObserveIncomingMessage inspecte un SMS/notification entrant pour repérer les codes OTP / 3D-Secure.
// Aucun contenu n'est conservé en mémoire après cet appel.
func (t *Tracker) ObserveIncomingMessage(body string) Alert {
	t.mu.Lock()
	defer t.mu.Unlock()

	asr := activeSessionRules.Load()
	if asr == nil || body == "" {
		return Alert{Level: LevelSafe}
	}

	if !containsOTPKeyword(body, asr) {
		return Alert{Level: LevelSafe}
	}

	now := t.nowFunc()

	// Nettoyage des anciens horodatages OTP hors fenêtre
	cutoff := now.Add(-asr.otpBurstWindow)
	validTimes := t.recentOTPTimes[:0]
	for _, ts := range t.recentOTPTimes {
		if ts.After(cutoff) {
			validTimes = append(validTimes, ts)
		}
	}
	t.recentOTPTimes = append(validTimes, now)

	// Cas 1 : Réception d'un code de sécurité pendant un appel avec un inconnu
	if t.isHighRiskCallWindow(asr) {
		return Alert{
			Level:   LevelCritical,
			Reasons: []string{"Code de sécurité (OTP / 3D-Secure) reçu pendant un appel avec un inconnu. Ne le dictez jamais à voix haute !"},
		}
	}

	// Cas 2 : Rafale de codes OTP sur un court laps de temps (tentative de prise de contrôle de compte)
	if len(t.recentOTPTimes) >= asr.otpBurstThreshold {
		return Alert{
			Level:   LevelWarning,
			Reasons: []string{"Plusieurs codes de sécurité reçus en quelques minutes. Quelqu'un tente peut-être d'accéder à l'un de vos comptes."},
		}
	}

	return Alert{Level: LevelSafe}
}

// isHighRiskCallWindow vérifie si un appel inconnu est en cours ou s'est terminé très récemment.
func (t *Tracker) isHighRiskCallWindow(rules *compiledSessionRules) bool {
	if t.inUnknownCall {
		return true
	}
	if !t.lastCallEndedAt.IsZero() {
		elapsed := t.nowFunc().Sub(t.lastCallEndedAt)
		if elapsed >= 0 && elapsed <= rules.postCallCooldown {
			return true
		}
	}
	return false
}

func isSensitiveTarget(target string, csr *compiledSessionRules) bool {
	if csr.sensitivePackages[target] {
		return true
	}

	// Nettoyage si target est une URL complète (ex: "https://sg.fr")
	cleanHost := rules.CleanDomain(target)
	for _, dom := range csr.sensitiveDomains {
		if cleanHost == dom || strings.HasSuffix(cleanHost, "."+dom) {
			return true
		}
		// Fallback pour les titres de fenêtres Desktop (ex: "BoursoBank — boursobank.com")
		if containsDomainToken(target, dom) {
			return true
		}
	}
	return false
}

// containsDomainToken vérifie la présence d'un domaine dans un texte/titre de fenêtre sans faux positif
// sur des suffixes de mots (ex: évite que "sg.fr" ou "cic.fr" ne matche "trafic.fr").
func containsDomainToken(text, domain string) bool {
	idx := strings.Index(text, domain)
	for idx != -1 {
		end := idx + len(domain)
		leftOK := idx == 0 || (!unicode.IsLetter(rune(text[idx-1])) && !unicode.IsDigit(rune(text[idx-1])) && text[idx-1] != '-')
		rightOK := end == len(text) || (!unicode.IsLetter(rune(text[end])) && !unicode.IsDigit(rune(text[end])) && text[end] != '-')
		if leftOK && rightOK {
			return true
		}
		next := strings.Index(text[idx+1:], domain)
		if next == -1 {
			break
		}
		idx = idx + 1 + next
	}
	return false
}

func containsOTPKeyword(body string, csr *compiledSessionRules) bool {
	normalized := rules.NormalizeText(body)
	for _, kw := range csr.otpKeywords {
		if rules.ContainsWord(normalized, kw) {
			return true
		}
	}
	return false
}
