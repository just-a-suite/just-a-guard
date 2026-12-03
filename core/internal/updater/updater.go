package updater

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"just-a-guard/core/internal/analyzer"
	"just-a-guard/core/internal/session"
	"just-a-guard/core/rules"
)

const (
	rawGitHubBase       = "https://raw.githubusercontent.com/just-a-suite/just-a-guard"
	rulesRelativePath   = "core/rules/default_rules.json"
	DefaultOpenPhishURL = "https://openphish.com/feed.txt"

	maxDownloadBytes = 5 * 1024 * 1024
	rulesFileName    = "cached_rules.json"
	phishFileName    = "cached_phishing.txt"
	userRulesFile    = "user_rules.json"
)

type Config struct {
	StorageDir   string
	RulesURL     string
	PhishFeedURL string
	HTTPClient   *http.Client
}

type SyncReport struct {
	RulesVersion       string
	PhishingDomainsCnt int
	SyncedAt           time.Time
}

type Updater struct {
	cfg Config
	mu  sync.Mutex
}

// RulesURLForChannel construit l'URL des règles selon le canal ("main" ou "dev").
func RulesURLForChannel(channel string) string {
	ch := strings.ToLower(strings.TrimSpace(channel))
	if ch != "dev" {
		ch = "main"
	}
	return fmt.Sprintf("%s/%s/%s", rawGitHubBase, ch, rulesRelativePath)
}

// SetChannel permet de basculer dynamiquement entre la branche stable ("main") et développement ("dev").
func (u *Updater) SetChannel(channel string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.cfg.RulesURL = RulesURLForChannel(channel)
}

func New(cfg Config) (*Updater, error) {
	if strings.TrimSpace(cfg.StorageDir) == "" {
		return nil, errors.New("updater: StorageDir est obligatoire")
	}
	if cfg.RulesURL == "" {
		cfg.RulesURL = RulesURLForChannel("main")
	}
	if cfg.PhishFeedURL == "" {
		cfg.PhishFeedURL = DefaultOpenPhishURL
	}
	if cfg.HTTPClient == nil {
		cfg.HTTPClient = &http.Client{
			Timeout: 15 * time.Second,
		}
	}

	if err := os.MkdirAll(cfg.StorageDir, 0o700); err != nil {
		return nil, fmt.Errorf("updater: impossible de créer le dossier de stockage : %w", err)
	}

	return &Updater{cfg: cfg}, nil
}

// applyUnifiedRules parse le JSON une seule fois et met à jour analyzer et session atomiquement.
func applyUnifiedRules(mainJSON []byte, userJSON []byte) error {
	unified, err := rules.ParseUnified(mainJSON, userJSON)
	if err != nil {
		return err
	}
	analyzer.ApplySpec(unified.Version, unified.Analyzer)
	session.ApplySpec(unified.Version, unified.Session)
	return nil
}

// LoadCachedRules charge immédiatement en mémoire les dernières règles sauvegardées sur disque.
func (u *Updater) LoadCachedRules() error {
	u.mu.Lock()
	defer u.mu.Unlock()

	rulesPath := filepath.Join(u.cfg.StorageDir, rulesFileName)
	userPath := filepath.Join(u.cfg.StorageDir, userRulesFile)
	phishPath := filepath.Join(u.cfg.StorageDir, phishFileName)

	var userBytes []byte
	if data, err := os.ReadFile(userPath); err == nil {
		userBytes = data
	}

	if rulesBytes, err := os.ReadFile(rulesPath); err == nil {
		if err := applyUnifiedRules(rulesBytes, userBytes); err != nil {
			return fmt.Errorf("updater: cache de règles corrompu : %w", err)
		}
	} else if len(userBytes) > 0 {
		if err := applyUnifiedRules(rules.DefaultJSON(), userBytes); err != nil {
			return fmt.Errorf("updater: règles utilisateur invalides : %w", err)
		}
	}

	if phishBytes, err := os.ReadFile(phishPath); err == nil {
		domains := parsePhishingFeed(phishBytes)
		if len(domains) > 0 {
			analyzer.UpdateKnownPhishingDomains(domains)
		}
	}

	return nil
}

// Sync télécharge le rules.json unifié et les listes publiques, puis recharge analyzer et session.
func (u *Updater) Sync(ctx context.Context) (SyncReport, error) {
	u.mu.Lock()
	defer u.mu.Unlock()

	var report SyncReport

	rulesBytes, err := u.fetchAnonymous(ctx, u.cfg.RulesURL)
	if err != nil {
		return report, fmt.Errorf("échec téléchargement des règles : %w", err)
	}

	var userBytes []byte
	if data, err := os.ReadFile(filepath.Join(u.cfg.StorageDir, userRulesFile)); err == nil {
		userBytes = data
	}

	if err := applyUnifiedRules(rulesBytes, userBytes); err != nil {
		return report, fmt.Errorf("règles téléchargées invalides : %w", err)
	}

	if err := atomicWriteFile(filepath.Join(u.cfg.StorageDir, rulesFileName), rulesBytes); err != nil {
		return report, fmt.Errorf("échec sauvegarde disque des règles : %w", err)
	}

	report.RulesVersion = analyzer.CurrentRulesVersion()

	if u.cfg.PhishFeedURL != "" {
		phishBytes, err := u.fetchAnonymous(ctx, u.cfg.PhishFeedURL)
		if err == nil && len(phishBytes) > 0 {
			domains := parsePhishingFeed(phishBytes)
			if len(domains) > 0 {
				analyzer.UpdateKnownPhishingDomains(domains)
				_ = atomicWriteFile(filepath.Join(u.cfg.StorageDir, phishFileName), phishBytes)
				report.PhishingDomainsCnt = len(domains)
			}
		}
	}

	report.SyncedAt = time.Now().UTC()
	return report, nil
}

// SaveUserRules enregistre les règles personnalisées de l'utilisateur et les applique immédiatement.
func (u *Updater) SaveUserRules(userJSON []byte) error {
	u.mu.Lock()
	defer u.mu.Unlock()

	userPath := filepath.Join(u.cfg.StorageDir, userRulesFile)
	if err := atomicWriteFile(userPath, userJSON); err != nil {
		return err
	}

	baseJSON := rules.DefaultJSON()
	rulesPath := filepath.Join(u.cfg.StorageDir, rulesFileName)
	if cachedBytes, err := os.ReadFile(rulesPath); err == nil {
		baseJSON = cachedBytes
	}

	return applyUnifiedRules(baseJSON, userJSON)
}

func (u *Updater) fetchAnonymous(ctx context.Context, targetURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "just-a-guard-updater/1.0")
	req.Header.Set("Cache-Control", "no-cache")

	resp, err := u.cfg.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("statut HTTP inattendu : %d", resp.StatusCode)
	}

	limitedReader := io.LimitReader(resp.Body, maxDownloadBytes+1)
	data, err := io.ReadAll(limitedReader)
	if err != nil {
		return nil, err
	}
	if len(data) > maxDownloadBytes {
		return nil, errors.New("fichier distant trop volumineux (> 5 Mo)")
	}

	return data, nil
}

func parsePhishingFeed(data []byte) []string {
	seen := make(map[string]bool)
	var domains []string

	scanner := bufio.NewScanner(bytes.NewReader(data))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		if !strings.HasPrefix(strings.ToLower(line), "http") {
			line = "https://" + line
		}

		parsed, err := url.Parse(line)
		if err != nil {
			continue
		}

		host := strings.ToLower(parsed.Hostname())
		if host != "" && strings.Contains(host, ".") && !seen[host] {
			seen[host] = true
			domains = append(domains, host)
		}
	}

	return domains
}

func atomicWriteFile(destPath string, data []byte) error {
	dir := filepath.Dir(destPath)
	tmpFile, err := os.CreateTemp(dir, ".tmp-guard-*")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	defer func() {
		if tmpPath != "" {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		_ = tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, destPath); err != nil {
		return err
	}
	tmpPath = ""
	return nil
}
