package core

import "strings"

// ThreatLevel représente le niveau de danger détecté par le moteur.
type ThreatLevel int

const (
	LevelSafe     ThreatLevel = 0
	LevelWarning  ThreatLevel = 1
	LevelCritical ThreatLevel = 2
)

// Verdict est le résultat retourné aux clients natifs (Android, Desktop, CLI).
type Verdict struct {
	Level         ThreatLevel
	ReasonsJoined string // Séparé par "\n" pour compatibilité directe avec gomobile (pas de []string en FFI)
	RulesVersion  string
}

// Reasons retourne les explications sous forme de slice Go standard.
func (v Verdict) Reasons() []string {
	if strings.TrimSpace(v.ReasonsJoined) == "" {
		return nil
	}
	return strings.Split(v.ReasonsJoined, "\n")
}

// IsThreat indique si un avertissement ou une alerte critique doit être affiché.
func (v Verdict) IsThreat() bool {
	return v.Level > LevelSafe
}
