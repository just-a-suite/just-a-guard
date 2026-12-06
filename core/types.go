package core

import "strings"

// Niveaux de menace (types int primitifs pour exposition directe via gomobile)
const (
	LevelSafe     = 0
	LevelWarning  = 1
	LevelCritical = 2
)

// Verdict est le résultat retourné aux clients natifs (Android, Desktop, CLI).
type Verdict struct {
	Level         int
	ReasonsJoined string // Séparé par "\n" pour compatibilité directe avec gomobile
	RulesVersion  string
}

func (v *Verdict) Reasons() []string {
	if v == nil || strings.TrimSpace(v.ReasonsJoined) == "" {
		return nil
	}
	return strings.Split(v.ReasonsJoined, "\n")
}

func (v *Verdict) IsThreat() bool {
	return v != nil && v.Level > LevelSafe
}
