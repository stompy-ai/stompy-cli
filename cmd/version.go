package cmd

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
	"github.com/stompy-ai/stompy-cli/internal/config"
	"github.com/stompy-ai/stompy-cli/internal/output"
	"github.com/stompy-ai/stompy-cli/internal/update"
)

// Version is set at build time via ldflags.
var Version = "dev"

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the stompy CLI version",
	Run: func(cmd *cobra.Command, args []string) {
		structured := getOutputFormat() == "json"
		fields := map[string]string{"version": Version}
		if !structured {
			fmt.Printf("stompy-cli %s\n", Version)
		}

		// Try to fetch API version from server
		apiURL := resolveAPIURL()
		if apiURL != "" {
			c := api.NewClient(apiURL, "", Version, false)
			// Ping health endpoint to get version headers
			_, _, err := c.Do(http.MethodGet, "/health", nil, url.Values{})
			if structured {
				fields["api_url"] = apiURL
				if err == nil {
					fields["api_version"] = c.APIVersion
				}
			} else if err == nil && c.APIVersion != "" {
				fmt.Printf("API: %s (server %s)\n", apiURL, c.APIVersion)
			} else {
				fmt.Printf("API: %s\n", apiURL)
			}
		}

		// Check for newer version
		latest := update.CheckForUpdate(Version, config.GetConfigDir())
		if structured {
			if latest != "" {
				fields["available"] = latest
			}
			printJSON(fields)
			return
		}
		if latest != "" {
			fmt.Printf("%s available: %s (run %s to upgrade)\n",
				output.Dim("Update"),
				output.Teal(latest),
				output.Teal("stompy update"))
		}
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
