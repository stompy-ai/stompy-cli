package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
	"github.com/stompy-ai/stompy-cli/internal/auth"
	"github.com/stompy-ai/stompy-cli/internal/config"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

var loginBrowser = auth.Login

var loginCmd = &cobra.Command{
	Use:   "login",
	Short: "Authenticate via OAuth 2.0 browser-based login (PKCE)",
	RunE: func(cmd *cobra.Command, args []string) error {
		env := currentEnvironment()
		apiURL := resolveAPIURL()

		tokenResp, err := loginBrowser(apiURL)
		if err != nil {
			return fmt.Errorf("login failed: %w", err)
		}

		expiry := time.Now().Add(time.Duration(tokenResp.ExpiresIn) * time.Second)
		if err := config.SaveTokens(env, tokenResp.AccessToken, tokenResp.RefreshToken, expiry, "", ""); err != nil {
			return fmt.Errorf("saving tokens: %w", err)
		}

		if printJSON(map[string]any{"environment": env, "status": "authenticated"}) {
			return nil
		}
		fmt.Printf("Login successful (%s)! Token saved to %s\n", env, config.GetConfigPath())
		return nil
	},
}

var logoutCmd = &cobra.Command{
	Use:   "logout",
	Short: "Clear stored authentication tokens",
	RunE: func(cmd *cobra.Command, args []string) error {
		env := currentEnvironment()
		if err := config.ClearTokens(env); err != nil {
			return fmt.Errorf("clearing tokens: %w", err)
		}
		if printJSON(map[string]any{"environment": env, "status": "logged_out"}) {
			return nil
		}
		fmt.Printf("Logged out of %s. Tokens cleared.\n", env)
		return nil
	},
}

var whoamiCmd = &cobra.Command{
	Use:   "whoami",
	Short: "Show current authentication status",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := config.Load(); err != nil {
			return err
		}

		env := currentEnvironment()

		// Check API key first
		if flagAPIKey != "" || config.GetAPIKey() != "" {
			token := flagAPIKey
			if token == "" {
				token = config.GetAPIKey()
			}
			fields := []output.KeyValue{
				{Key: "Environment", Value: string(env)},
				{Key: "Auth Method", Value: "API Key"},
				{Key: "Status", Value: "Authenticated"},
			}
			printWhoami(append(fields, usageFields(token)...), token)
			return nil
		}

		// Check OAuth tokens, scoped to the target environment
		token := config.GetAccessToken(env)
		if token == "" {
			if printJSON(map[string]any{"environment": env, "status": "unauthenticated"}) {
				return nil
			}
			fmt.Printf("Not authenticated against %s. Run 'stompy login' to authenticate.\n", env)
			return nil
		}

		expiry := config.GetTokenExpiry(env)
		email := config.GetEmail(env)
		status := "Valid"
		if auth.IsExpired(expiry) {
			status = "Expired; run " + sessionLoginCommand(env)
			if config.GetRefreshToken(env) != "" {
				status = "Expired; renews on next command"
			}
		}

		fields := []output.KeyValue{
			{Key: "Environment", Value: string(env)},
			{Key: "Auth Method", Value: "OAuth 2.0 (PKCE)"},
			{Key: "Status", Value: status},
		}
		if email != "" {
			fields = append(fields, output.KeyValue{Key: "Email", Value: email})
		}
		if !expiry.IsZero() {
			fields = append(fields, output.KeyValue{Key: "Token Expiry", Value: expiry.Local().Format(time.RFC3339)})
		}
		fields = append(fields, usageFields(token)...)

		if auth.IsExpired(expiry) {
			token = ""
		}
		printWhoami(fields, token)
		return nil
	},
}

func sessionLoginCommand(env config.Environment) string {
	if env == config.EnvStaging {
		return "stompy login --use-staging"
	}
	return "stompy login"
}

// usageFields fetches GET /billing/usage (STOMPY-2187) for `whoami`
// (STOMPY-2232 item 2) and renders it as key/value rows: Tier, Units Used
// (used/cap, or the unavailable reason when the meter can't measure — never
// a fabricated 0), and Resets (only for a windowed, non-lifetime cap).
// Usage is best-effort: a fetch error (old server, network) leaves whoami's
// auth-status answer intact rather than failing the command over it.
func usageFields(token string) []output.KeyValue {
	client := api.NewClient(resolveAPIURL(), token, Version, flagVerbose)
	usage, err := client.GetUsage()
	if err != nil || usage == nil {
		return nil
	}
	fields := []output.KeyValue{{Key: "Tier", Value: usage.Tier}}
	switch {
	case usage.UnavailableReason != nil && *usage.UnavailableReason != "":
		fields = append(fields, output.KeyValue{Key: "Units Used", Value: "unavailable (" + *usage.UnavailableReason + ")"})
	case usage.UnitsUsed != nil:
		units := usage.UnitsUsed.String()
		if usage.Cap != nil {
			units += fmt.Sprintf(" / %d", *usage.Cap)
		}
		fields = append(fields, output.KeyValue{Key: "Units Used", Value: units})
		if w := usage.UnitWeights; w != nil {
			fields = append(fields, output.KeyValue{Key: "Unit Weights", Value: fmt.Sprintf("context %s, document %s, ticket %s", w.Context, w.Document, w.Ticket)})
		}
		if usage.PeriodEnd != nil && *usage.PeriodEnd != "" {
			fields = append(fields, output.KeyValue{Key: "Resets", Value: *usage.PeriodEnd})
		}
	}
	return fields
}

func init() {
	rootCmd.AddCommand(loginCmd)
	rootCmd.AddCommand(logoutCmd)
	rootCmd.AddCommand(whoamiCmd)
}
