package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"just-a-guard/core"
	"just-a-guard/core/rules"
)

func main() {
	senderFlag := flag.String("sender", "", "Expéditeur du message (ex: 38663, 0612345678)")
	msgFlag := flag.String("msg", "", "Contenu du message à analyser")
	demoFlag := flag.Bool("demo", false, "Exécuter une démonstration complète des scénarios d'attaque")
	channelFlag := flag.String("channel", "main", "Canal de règles GitHub à utiliser (main ou dev)")
	syncFlag := flag.Bool("sync", false, "Synchroniser les définitions depuis Internet avant l'analyse")
	rulesFileFlag := flag.String("rules", "", "Chemin vers un fichier JSON de règles personnalisées à charger")
	validateFileFlag := flag.String("validate", "", "Vérifier le formatage et la validité d'un fichier JSON de règles")
	resetFlag := flag.Bool("reset", false, "Supprimer les règles personnalisées et revenir aux règles par défaut")
	flag.Parse()

	// Mode 0 : Validation statique d'un fichier de règles JSON
	if *validateFileFlag != "" {
		if !validateRulesFile(*validateFileFlag) {
			os.Exit(1)
		}
		return
	}

	// Stockage temporaire local pour le cache de la CLI
	cacheDir := filepath.Join(os.TempDir(), "just-a-guard-cli")
	guard, err := core.NewGuard(cacheDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur d'initialisation : %v\n", err)
		os.Exit(1)
	}
	guard.SetRulesChannel(*channelFlag)

	if *resetFlag {
		if err := guard.ResetUserRules(); err != nil {
			fmt.Fprintf(os.Stderr, "Erreur réinitialisation des règles : %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("🔄 Règles personnalisées supprimées (version active : v%s)\n", guard.CurrentRulesVersion())
	}

	if *syncFlag {
		fmt.Printf("🔄 Synchronisation des règles (canal %s)...\n", *channelFlag)
		ver, err := guard.SyncDefinitions(15)
		if err != nil {
			fmt.Fprintf(os.Stderr, "⚠️  Échec synchronisation : %v\n", err)
		} else {
			fmt.Printf("✅ Règles à jour (v%s)\n", ver)
		}
	}

	if *rulesFileFlag != "" {
		raw, err := os.ReadFile(*rulesFileFlag)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Erreur lecture fichier règles %s : %v\n", *rulesFileFlag, err)
			os.Exit(1)
		}
		if err := guard.SaveUserRules(string(raw)); err != nil {
			fmt.Fprintf(os.Stderr, "Règles personnalisées invalides : %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("📋 Règles personnalisées chargées depuis %s (v%s)\n", *rulesFileFlag, guard.CurrentRulesVersion())
	}

	// Mode 1 : Démonstration automatisée
	if *demoFlag {
		runDemo(guard)
		return
	}

	// Mode 2 : Analyse directe en ligne de commande (one-shot)
	if *msgFlag != "" {
		sender := *senderFlag
		if sender == "" {
			sender = "INCONNU"
		}
		verdict := guard.AnalyzeIncomingMessage(sender, *msgFlag)
		printVerdict(verdict)
		if verdict.IsThreat() {
			os.Exit(1)
		}
		return
	}

	// Mode 3 : Simulateur interactif (REPL)
	runInteractive(guard)
}

func validateRulesFile(path string) bool {
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("❌ Impossible de lire le fichier %q : %v\n", path, err)
		return false
	}

	spec, err := rules.ValidateUserRules(raw)
	if err != nil {
		fmt.Printf("❌ Fichier de règles invalide (%s) :\n   • %v\n", path, err)
		return false
	}

	fmt.Printf("✅ Fichier de règles valide : %s\n", path)
	fmt.Printf("   • Marques protégées    : %d\n", len(spec.Analyzer.ProtectedBrands))
	fmt.Printf("   • Raccourcisseurs      : %d\n", len(spec.Analyzer.Shorteners))
	fmt.Printf("   • Extensions à risque  : %d\n", len(spec.Analyzer.RiskyTLDs))
	fmt.Printf("   • Mots-clés d'urgence  : %d\n", len(spec.Analyzer.UrgencyKeywords))
	fmt.Printf("   • Domaines phishing    : %d\n", len(spec.Analyzer.KnownPhishingDomains))
	fmt.Printf("   • Domaines racines sûrs: %d\n", len(spec.Analyzer.SafeRootDomains))
	fmt.Printf("   • Packages sensibles   : %d\n", len(spec.Session.SensitivePackages))
	fmt.Printf("   • Domaines sensibles   : %d\n", len(spec.Session.SensitiveDomains))
	fmt.Printf("   • Mots-clés OTP        : %d\n", len(spec.Session.OTPKeywords))
	return true
}

func runDemo(g *core.Guard) {
	fmt.Printf("🛡️  just-a-guard CLI — Mode Démonstration (Règles v%s)\n", g.CurrentRulesVersion())
	fmt.Println(strings.Repeat("=", 65))

	fmt.Println("\n[1] Réception d'un SMS légitime d'Ameli :")
	printVerdict(g.AnalyzeIncomingMessage("38663", "Votre décompte est disponible sur https://ameli.fr"))

	fmt.Println("\n[2] Réception d'un SMS de phishing (domaine sosie) :")
	printVerdict(g.AnalyzeIncomingMessage("0612345678", "Carte vitale à renouveler sous 24h : https://ameli-renouvellement.fr"))

	fmt.Println("\n[3] Simulation faux conseiller bancaire :")
	fmt.Println("    -> L'utilisateur décroche un appel d'un numéro inconnu...")
	g.UpdateCallState(true, true)
	fmt.Println("    -> L'utilisateur ouvre son application bancaire (Boursorama)...")
	printVerdict(g.NotifySensitiveContext("com.boursorama.android.clients"))

	fmt.Println("    -> Réception d'un code 3D-Secure pendant l'appel...")
	printVerdict(g.AnalyzeIncomingMessage("BANQUE", "Votre code de sécurité 3D-Secure est 849201. Ne le communiquez jamais."))

	g.UpdateCallState(false, true)
	fmt.Println(strings.Repeat("=", 65))
}

func printHelp() {
	fmt.Println("Commandes disponibles :")
	fmt.Println("  sms <expediteur> | <message>   -> Analyser un SMS/message entrant")
	fmt.Println("  call unknown                   -> Simuler un appel entrant (numéro inconnu)")
	fmt.Println("  call known                     -> Simuler un appel entrant (contact connu)")
	fmt.Println("  hangup                         -> Raccrocher l'appel en cours")
	fmt.Println("  app <package_ou_domaine>       -> Simuler l'ouverture d'une app/page (ex: com.boursorama.android.clients)")
	fmt.Println("  validate <fichier.json>        -> Vérifier la syntaxe et le format d'un fichier de règles")
	fmt.Println("  rules <chemin_fichier.json>    -> Charger et activer un fichier JSON de règles")
	fmt.Println("  reset                          -> Supprimer les règles personnalisées et revenir aux règles par défaut")
	fmt.Println("  channel <main|dev>             -> Choisir la branche GitHub des règles")
	fmt.Println("  sync                           -> Mettre à jour les définitions depuis Internet")
	fmt.Println("  version                        -> Afficher la version active des règles")
	fmt.Println("  demo                           -> Lancer les scénarios de démonstration")
	fmt.Println("  help                           -> Afficher cette aide")
	fmt.Println("  quit                           -> Quitter")
}

func runInteractive(g *core.Guard) {
	fmt.Printf("🛡️  just-a-guard CLI Interactive (Règles v%s)\n", g.CurrentRulesVersion())
	printHelp()
	fmt.Println(strings.Repeat("-", 65))

	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("\nguard> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		lower := strings.ToLower(line)
		switch {
		case lower == "quit" || lower == "exit":
			fmt.Println("Au revoir !")
			return

		case lower == "help" || lower == "?":
			printHelp()

		case lower == "version":
			fmt.Printf("📦 Version des règles actives : v%s\n", g.CurrentRulesVersion())

		case lower == "demo":
			runDemo(g)

		case lower == "call unknown":
			fmt.Println("📞 Appel en cours avec un numéro INCONNU.")
			printVerdict(g.UpdateCallState(true, true))

		case lower == "call known":
			fmt.Println("📞 Appel en cours avec un contact CONNU.")
			printVerdict(g.UpdateCallState(true, false))

		case lower == "hangup":
			fmt.Println("📵 Appel terminé (fenêtre de vigilance post-appel active).")
			printVerdict(g.UpdateCallState(false, true))

		case lower == "reset":
			if err := g.ResetUserRules(); err != nil {
				fmt.Printf("❌ Erreur lors de la réinitialisation : %v\n", err)
			} else {
				fmt.Printf("🔄 Règles personnalisées supprimées (version active : v%s)\n", g.CurrentRulesVersion())
			}

		case strings.HasPrefix(lower, "app "):
			target := strings.TrimSpace(line[4:])
			fmt.Printf("📱 Ouverture du contexte : %s\n", target)
			printVerdict(g.NotifySensitiveContext(target))

		case strings.HasPrefix(lower, "sms "):
			payload := strings.TrimSpace(line[4:])
			parts := strings.SplitN(payload, "|", 2)
			sender := "INCONNU"
			body := payload
			if len(parts) == 2 {
				sender = strings.TrimSpace(parts[0])
				body = strings.TrimSpace(parts[1])
			}
			printVerdict(g.AnalyzeIncomingMessage(sender, body))

		case strings.HasPrefix(lower, "validate "):
			path := strings.TrimSpace(line[9:])
			validateRulesFile(path)

		case strings.HasPrefix(lower, "rules "):
			path := strings.TrimSpace(line[6:])
			raw, err := os.ReadFile(path)
			if err != nil {
				fmt.Printf("❌ Impossible de lire %s : %v\n", path, err)
				continue
			}
			if _, err := rules.ValidateUserRules(raw); err != nil {
				fmt.Printf("❌ Fichier de règles invalide : %v\n", err)
				continue
			}
			if err := g.SaveUserRules(string(raw)); err != nil {
				fmt.Printf("❌ Échec application des règles : %v\n", err)
				continue
			}
			fmt.Printf("✅ Règles chargées et fusionnées (version active : v%s)\n", g.CurrentRulesVersion())

		case strings.HasPrefix(lower, "channel "):
			ch := strings.ToLower(strings.TrimSpace(line[8:]))
			if ch != "main" && ch != "dev" {
				fmt.Println("⚠️  Canal invalide : utilisez 'main' ou 'dev'.")
				continue
			}
			g.SetRulesChannel(ch)
			fmt.Printf("🔀 Canal de règles basculé sur : %s\n", ch)

		case lower == "sync":
			fmt.Println("🔄 Synchronisation des définitions publiques en cours...")
			ver, err := g.SyncDefinitions(15)
			if err != nil {
				fmt.Printf("❌ Erreur de synchronisation : %v\n", err)
			} else {
				fmt.Printf("✅ Définition mise à jour avec succès (version %s)\n", ver)
			}

		default:
			fmt.Println("❓ Commande inconnue (tapez 'help'). Exemple : sms 0612345678 | Votre colis est bloqué sur http://suivi.xyz")
		}
	}
}

func printVerdict(v *core.Verdict) {
	switch v.Level {
	case core.LevelSafe:
		fmt.Println("   ✅ VERDICT : SAFE (Aucune menace détectée)")
	case core.LevelWarning:
		fmt.Println("   ⚠️  VERDICT : WARNING (Prudence recommandée)")
	case core.LevelCritical:
		fmt.Println("   🚨 VERDICT : CRITICAL (DANGER ÉLEVÉ — ACTION BLOQUÉE)")
	}

	for _, reason := range v.Reasons() {
		fmt.Printf("      • %s\n", reason)
	}
}
