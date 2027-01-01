package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
	"github.com/stompy-ai/stompy-cli/internal/output"
)

// Treat a pasted URL as an address only. The selected API and credentials
// never follow the link, and write commands retain their existing syntax.
func resolveRecallRef(ref string) (string, string, string, error) {
	handlePath := strings.HasPrefix(ref, "@") && strings.Count(ref, "/") == 3
	if !handlePath && !strings.Contains(ref, "://") {
		return resolveTopicRef(ref)
	}
	invalid := fmt.Errorf("invalid context link: expected https://www.stompy.ai/@handle/project/c/topic@version")
	path := ref
	if !handlePath {
		u, err := url.Parse(ref)
		if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
			return "", "", "", invalid
		}
		switch strings.ToLower(u.Host) {
		case "www.stompy.ai", "stompy.ai", "staging.stompy.ai":
		default:
			return "", "", "", invalid
		}
		path = strings.TrimPrefix(u.EscapedPath(), "/")
	}
	parts := strings.Split(path, "/")
	if len(parts) != 4 || !strings.HasPrefix(parts[0], "@") || parts[2] != "c" {
		return "", "", "", invalid
	}
	parts[0] = strings.TrimPrefix(parts[0], "@")
	for i, v := range parts {
		value, err := url.PathUnescape(v)
		if err != nil || strings.TrimSpace(value) == "" || value == "." || value == ".." || strings.ContainsAny(value, "/\\") || strings.IndexFunc(value, unicode.IsControl) >= 0 || (i != 3 && strings.Contains(value, "@")) {
			return "", "", "", invalid
		}
		parts[i] = value
	}
	topic, version, pinned := strings.Cut(parts[3], "@")
	if topic == "" || topic == "." || topic == ".." || (pinned && (version == "" || strings.Contains(version, "@"))) {
		return "", "", "", invalid
	}
	return resolveTopicRef(parts[0] + "/" + parts[1] + "/" + parts[3])
}

var contextRecallCmd = &cobra.Command{
	Use:   "recall <topic>",
	Short: "Recall (read) a context",
	Long: `Recall (read) a context. Accepts deeplink syntax:

  stompy context recall https://www.stompy.ai/@handle/project/c/topic@1.0
  stompy context recall project/topic
  stompy context recall _global/topic
  stompy context recall project/topic@v1.0
  stompy context recall plain-topic@v2`,
	Args: exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		versionFlag, _ := cmd.Flags().GetString("version")
		project, topic, versionRef, err := resolveRecallRef(args[0])
		if err != nil {
			return err
		}

		// --version flag takes precedence over @version suffix in deeplink
		version := versionFlag
		if version == "" {
			version = versionRef
		}

		resp, err := apiClient.GetContext(project, topic, version)
		if err != nil {
			var failure *api.APIError
			if errors.As(err, &failure) && failure.StatusCode == http.StatusNotFound && len(failure.DidYouMean) > 0 {
				printJSON(failure)
			}
			return err
		}
		if printWire(resp.WireJSON()) {
			return nil
		}

		f := getFormatter()
		fields := []output.KeyValue{
			{Key: "Topic", Value: resp.Topic},
			{Key: "Version", Value: resp.Version},
			{Key: "Priority", Value: resp.Priority},
		}
		fields = append(fields, volatilityFields(resp.Volatility)...)
		if len(resp.Tags) > 0 {
			fields = append(fields, output.KeyValue{Key: "Tags", Value: strings.Join(resp.Tags, ", ")})
		}
		if resp.Contradiction != "" {
			fields = append(fields, output.KeyValue{Key: "Review", Value: resp.Contradiction})
		}
		fields = append(fields, output.KeyValue{Key: "Content", Value: resp.Content})

		fmt.Print(f.FormatSingle(fields))
		return nil
	},
}
