package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"just-a-guard/core"
)

func main() {
	senderFlag := flag.String("sender", "", "Expéditeur du message (ex: 38663, 0612345678)")
	msgFlag := flag.String("msg", "", "Contenu du message à analyser")
	demoFlag := flag.Bool("demo", false, "Exécuter une démonstration complète des scénarios d'attaque")
	channelFlag := flag.String("channel", "main", "Canal de règles GitHub à utiliser (main ou dev)")
	flag.Parse()

	// Stockage temporaire local pour le cache de la CLI
	cacheDir := filepath.Join(os.TempDir(), "just-a-guard-cli")
	guard, err := core.NewGuard(cacheDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Erreur d'initialisation : %v\n", err)
		os.Exit(1)
	}
	guard.SetRulesChannel(*channelFlag)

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

func runInteractive(g *core.Guard) {
	fmt.Printf("🛡️  just-a-guard CLI Interactive (Règles v%s)\n", g.CurrentRulesVersion())
	fmt.Println("Commandes disponibles :")
	fmt.Println("  sms <expediteur> | <message>   -> Analyser un SMS/message entrant")
	fmt.Println("  call unknown                   -> Simuler un appel entrant (numéro inconnu)")
	fmt.Println("  call known                     -> Simuler un appel entrant (contact connu)")
	fmt.Println("  hangup                         -> Raccrocher l'appel en cours")
	fmt.Println("  app <package_ou_domaine>       -> Simuler l'ouverture d'une app/page (ex: com.boursorama.android.clients)")
	fmt.Println("  channel <main|dev>             -> Choisir la branche GitHub des règles")
	fmt.Println("  sync                           -> Mettre à jour les définitions depuis Internet")
	fmt.Println("  demo                           -> Lancer les scénarios de démonstration")
	fmt.Println("  quit                           -> Quitter")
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
			fmt.Println("❓ Commande inconnue. Exemple : sms 0612345678 | Votre colis est bloqué sur http://suivi.xyz")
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
