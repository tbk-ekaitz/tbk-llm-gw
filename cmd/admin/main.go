package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/tbk-ekaitz/tbk-llm-gw/internal/config"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/models"
	"github.com/tbk-ekaitz/tbk-llm-gw/internal/storage"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	cfg := config.Load()
	store, err := storage.New(cfg.DataDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading storage: %v\n", err)
		os.Exit(1)
	}

	command := os.Args[1]

	switch command {
	case "list":
		listAccounts(store)
	case "delete":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: network base IP required")
			fmt.Fprintln(os.Stderr, "Usage: admin delete <network_base_ip>")
			os.Exit(1)
		}
		deleteAccount(store, os.Args[2])
	case "revoke-key":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: API key required")
			fmt.Fprintln(os.Stderr, "Usage: admin revoke-key <api_key>")
			os.Exit(1)
		}
		revokeKey(store, os.Args[2])
	case "info":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "Error: network base IP required")
			fmt.Fprintln(os.Stderr, "Usage: admin info <network_base_ip>")
			os.Exit(1)
		}
		showAccountInfo(store, os.Args[2])
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("TBK LLM Gateway Admin CLI")
	fmt.Println()
	fmt.Println("Usage: admin <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  list                     List all accounts")
	fmt.Println("  info <network_ip>        Show detailed account info")
	fmt.Println("  delete <network_ip>      Delete an account")
	fmt.Println("  revoke-key <api_key>     Revoke a specific API key")
	fmt.Println()
	fmt.Println("Environment variables:")
	fmt.Println("  DATA_DIR                 Data directory (default: ./data)")
}

func listAccounts(store *storage.Storage) {
	accounts := store.ListAccounts()

	if len(accounts) == 0 {
		fmt.Println("No accounts found.")
		return
	}

	fmt.Printf("Found %d account(s):\n\n", len(accounts))
	fmt.Printf("%-20s %-15s %-12s %-10s %s\n", "NETWORK", "TOTAL SPENT", "PERM KEY", "VOL KEYS", "CREATED")
	fmt.Println(strings.Repeat("-", 80))

	for _, acc := range accounts {
		permKey := "none"
		if acc.PermanentKey != nil {
			permKey = acc.PermanentKey.Key[:12] + "..."
		}

		fmt.Printf("%-20s $%-14.4f %-12s %-10d %s\n",
			acc.IPNetwork,
			acc.TotalSpent,
			permKey,
			len(acc.VolatileKeys),
			acc.CreatedAt.Format("2006-01-02"),
		)
	}
}

func showAccountInfo(store *storage.Storage, networkBase string) {
	account := store.GetAccount(networkBase)
	if account == nil {
		fmt.Fprintf(os.Stderr, "Account not found: %s\n", networkBase)
		os.Exit(1)
	}

	fmt.Printf("Account: %s\n", account.IPNetwork)
	fmt.Printf("ID: %s\n", account.ID)
	fmt.Printf("Created: %s\n", account.CreatedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Last Access: %s\n", account.LastAccessedAt.Format("2006-01-02 15:04:05"))
	fmt.Printf("Total Spent: $%.4f\n", account.TotalSpent)
	fmt.Println()

	if account.PermanentKey != nil {
		fmt.Println("Permanent Key:")
		printKeyInfo(account.PermanentKey)
	} else {
		fmt.Println("Permanent Key: none")
	}

	fmt.Println()
	fmt.Printf("Volatile Keys (%d):\n", len(account.VolatileKeys))
	if len(account.VolatileKeys) == 0 {
		fmt.Println("  (none)")
	} else {
		for i := range account.VolatileKeys {
			fmt.Printf("  [%d] ", i+1)
			printKeyInfo(&account.VolatileKeys[i])
		}
	}
}

func printKeyInfo(key *models.APIKey) {
	name := key.Name
	if name == "" {
		name = "(unnamed)"
	}
	fmt.Printf("%s... - %s\n", key.Key[:20], name)
	fmt.Printf("      Created: %s, Last Used: %s\n",
		key.CreatedAt.Format("2006-01-02 15:04"),
		key.LastUsed.Format("2006-01-02 15:04"))
	fmt.Printf("      Requests: %d, Tokens In: %d, Tokens Out: %d, Cost: $%.4f\n",
		key.Usage.RequestCount, key.Usage.TokensIn, key.Usage.TokensOut, key.Usage.TotalCost)
}

func deleteAccount(store *storage.Storage, networkBase string) {
	account := store.GetAccount(networkBase)
	if account == nil {
		fmt.Fprintf(os.Stderr, "Account not found: %s\n", networkBase)
		os.Exit(1)
	}

	fmt.Printf("Are you sure you want to delete account %s? (yes/no): ", networkBase)
	reader := bufio.NewReader(os.Stdin)
	response, _ := reader.ReadString('\n')
	response = strings.TrimSpace(strings.ToLower(response))

	if response != "yes" {
		fmt.Println("Cancelled.")
		return
	}

	if err := store.DeleteAccount(networkBase); err != nil {
		fmt.Fprintf(os.Stderr, "Error deleting account: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Account %s deleted successfully.\n", networkBase)
}

func revokeKey(store *storage.Storage, apiKey string) {
	if err := store.RevokeAPIKey(apiKey); err != nil {
		fmt.Fprintf(os.Stderr, "Error revoking key: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("API key revoked successfully.")
}
