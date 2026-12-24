package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
	"golang.org/x/term"
)

func newAccountKeyCmd() *cobra.Command {
	parent := &cobra.Command{Use: "account-key", Short: "Manage account API keys with your signed-in account"}
	create := &cobra.Command{Use: "create <name>", Short: "Create a read-only key by default and show the secret once", Args: exactArgs(1),
		Example: "  stompy account-key create Pi --select foo --select alice/bar\n  stompy account-key create Backup --all --expires-at 2027-02-01T00:00:00Z", RunE: createAccountKey}
	create.Flags().StringArray("select", nil, "Project name or owner/name from project list, repeat for more projects")
	create.Flags().Bool("secret-only", false, "Allow redirected output and print just the secret for a script")
	create.Flags().Bool("all", false, "Include current and future accessible projects and user-global reads")
	create.Flags().Bool("write", false, "Allow project writes within your current role")
	create.Flags().String("expires-at", "", "Optional expiry in RFC3339 format")
	parent.AddCommand(create, &cobra.Command{Use: "list", Short: "List account keys, scopes and IDs", Args: cobra.NoArgs, RunE: listAccountKeys},
		&cobra.Command{Use: "revoke <id>", Short: "Revoke one account key by ID", Args: exactArgs(1), RunE: revokeAccountKey})
	return parent
}

func init() { rootCmd.AddCommand(newAccountKeyCmd()) }

func createAccountKey(cmd *cobra.Command, args []string) error {
	addresses, _ := cmd.Flags().GetStringArray("select")
	all, _ := cmd.Flags().GetBool("all")
	write, _ := cmd.Flags().GetBool("write")
	expires, _ := cmd.Flags().GetString("expires-at")
	if all == (len(addresses) > 0) {
		return fmt.Errorf("choose either --select <address> or --all")
	}
	body := map[string]any{"name": args[0], "scope": "all", "access": "read", "projects": []string{}, "expires_at": nil}
	if write {
		body["access"] = "read_write"
	}
	if expires != "" {
		expiry, err := time.Parse(time.RFC3339, expires)
		if err != nil || !expiry.After(time.Now()) {
			return fmt.Errorf("choose a future RFC3339 expiry")
		}
		body["expires_at"] = expiry.UTC()
	}
	secretOnly, _ := cmd.Flags().GetBool("secret-only")
	if !secretOnly && !term.IsTerminal(int(os.Stdout.Fd())) {
		return fmt.Errorf("creating a key requires a terminal on stdout or --secret-only for a script")
	}
	if !all {
		refs, err := apiClient.AccountKeyRefs(addresses)
		if err != nil {
			return err
		}
		body["scope"], body["projects"] = "selected", refs
	}
	var raw json.RawMessage
	if err := apiClient.Post("/account-keys", body, &raw); err != nil {
		return err
	}
	var receipt struct {
		Key    api.AccountKey
		Secret string
	}
	if json.Unmarshal(raw, &receipt) != nil || receipt.Key.ID == "" || receipt.Secret == "" {
		return fmt.Errorf("missing key receipt, check stompy account-key list before creating another key")
	}
	if secretOnly {
		value := receipt.Secret
		if !isTableOutput() {
			// A quoted JSON string is also a YAML scalar. Never emit the key metadata here.
			encoded, _ := json.Marshal(value)
			value = string(encoded)
		}
		if _, err := fmt.Fprintln(os.Stdout, value); err != nil {
			return fmt.Errorf("key created but output failed. Check stompy account-key list before retrying")
		}
		return nil
	}
	fmt.Fprintln(os.Stderr, "Store the secret now. It is shown only once.")
	if !printWire(raw) {
		fmt.Printf("ID: %s\nSecret: %s\n", receipt.Key.ID, receipt.Secret)
	}
	return nil
}

func accountKeyProjects(key api.AccountKey) string {
	if key.Scope != "selected" {
		return key.Scope
	}
	if len(key.Projects) == 0 {
		return "No projects left"
	}
	var labels []string
	for _, project := range key.Projects {
		if project.Address != "" {
			labels = append(labels, project.Address)
		}
	}
	if n := len(key.Projects) - len(labels); n > 0 {
		noun := "projects"
		if n == 1 {
			noun = "project"
		}
		note := fmt.Sprintf("%d %s cannot be named right now", n, noun)
		if len(labels) == 0 {
			return note
		}
		return "selected (" + strings.Join(labels, ", ") + ")\n" + note
	}
	return "selected (" + strings.Join(labels, ", ") + ")"
}

func listAccountKeys(_ *cobra.Command, _ []string) error {
	var raw json.RawMessage
	if err := apiClient.Get("/account-keys", nil, &raw); err != nil {
		return err
	}
	var response struct{ Keys []api.AccountKey }
	if json.Unmarshal(raw, &response) != nil || response.Keys == nil {
		return fmt.Errorf("invalid key list")
	}
	if printWire(raw) {
		return nil
	}
	var rows [][]string
	for _, key := range response.Keys {
		rows = append(rows, []string{key.ID, key.Name, key.Access, accountKeyProjects(key), key.Status, key.ExpiresAt})
	}
	if len(rows) == 0 {
		fmt.Println("No account keys.")
		return nil
	}
	fmt.Print(getFormatter().FormatTable([]string{"ID", "Name", "Access", "Projects", "Status", "Expires"}, rows))
	return nil
}

func revokeAccountKey(_ *cobra.Command, args []string) error {
	if err := apiClient.RevokeAccountKey(args[0]); err != nil {
		return err
	}
	if isTableOutput() {
		fmt.Println("Revoked account key", args[0])
	} else {
		printReceiptObject(map[string]any{"id": args[0], "revoked": true})
	}
	return nil
}
