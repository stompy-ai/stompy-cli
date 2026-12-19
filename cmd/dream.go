package cmd

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
	"gopkg.in/yaml.v3"
)

func init() {
	dream := &cobra.Command{Use: "dream", Short: "Review dreaming proposals"}
	rootCmd.AddCommand(dream)
	dream.AddCommand(newDispositionCommand())
}

func newDispositionCommand() *cobra.Command {
	var req api.DispositionRequest
	var reason string
	var deferDays, reviewDays int
	cmd := &cobra.Command{
		Use:   "disposition",
		Short: "Record a decision on a specific dream proposal revision",
		Long: "Record keep, accept, defer or dismiss. Accept alone only records a decision. " +
			"Use --apply-lifecycle to request a lifecycle change. Retry the identical request with the same --operation-key.",
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			project, err := getProject()
			if err != nil {
				return err
			}
			input := req
			f := cmd.Flags()
			if f.Changed("reason") {
				input.Reason = &reason
			}
			if f.Changed("defer-days") {
				input.DeferDays = &deferDays
			}
			if f.Changed("review-after-days") {
				input.ReviewAfterDays = &reviewDays
			}
			if f.Changed("apply-lifecycle") && input.ApplyLifecycle == "" {
				return fmt.Errorf("--apply-lifecycle requires archived or parked")
			}
			if err := validateDisposition(input); err != nil {
				return err
			}
			body, err := apiClient.RecordDisposition(project, input)
			if getOutputFormat() == "json" && json.Valid(body) {
				fmt.Println(string(body))
			}
			if err != nil {
				return err
			}
			return showDisposition(body)
		},
	}
	f := cmd.Flags()
	f.StringVar(&req.ProposalID, "proposal-id", "", "Proposal UUID")
	f.Int64Var(&req.Revision, "revision", 0, "Reviewed proposal revision")
	f.StringVar(&req.MaterialHash, "material-hash", "", "Reviewed material hash (64 lowercase hex characters)")
	f.StringVar(&req.CorpusGeneration, "corpus-generation", "", "Reviewed corpus UUID")
	f.Int64Var(&req.TopicGeneration, "topic-generation", 0, "Reviewed topic generation")
	f.StringVar(&req.Choice, "choice", "", "keep, accept, defer or dismiss")
	f.StringVar(&req.OperationKey, "operation-key", "", "Caller-supplied retry key for this decision")
	f.StringVar(&reason, "reason", "", "Optional explanation")
	f.IntVar(&deferDays, "defer-days", 0, "Days to defer (1–30, only with defer)")
	f.StringVar(&req.ApplyLifecycle, "apply-lifecycle", "", "Explicitly request archived or parked with accept")
	f.IntVar(&reviewDays, "review-after-days", 0, "Days until review (0–3650, only with parked)")
	for _, name := range []string{"proposal-id", "revision", "material-hash", "corpus-generation", "topic-generation", "choice", "operation-key"} {
		_ = cmd.MarkFlagRequired(name)
	}
	return cmd
}

var dispositionUUID = regexp.MustCompile(`(?i)^([0-9a-f]{32}|[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12})$`)
var dispositionHash = regexp.MustCompile(`^[0-9a-f]{64}$`)

func validateDisposition(r api.DispositionRequest) error {
	switch r.Choice {
	case "keep", "accept", "defer", "dismiss":
	default:
		return fmt.Errorf("--choice must be keep, accept, defer or dismiss")
	}
	validText := func(s string, n int) bool {
		return utf8.ValidString(s) && !strings.ContainsRune(s, 0) && utf8.RuneCountInString(s) <= n
	}
	switch {
	case !dispositionUUID.MatchString(r.ProposalID) || !dispositionUUID.MatchString(r.CorpusGeneration):
		return fmt.Errorf("--proposal-id and --corpus-generation must be UUIDs")
	case r.Revision <= 0 || r.TopicGeneration <= 0:
		return fmt.Errorf("--revision and --topic-generation must be positive")
	case !dispositionHash.MatchString(r.MaterialHash):
		return fmt.Errorf("--material-hash requires 64 lowercase hex characters")
	case strings.TrimSpace(r.OperationKey) == "" || !validText(r.OperationKey, 128):
		return fmt.Errorf("--operation-key requires 1–128 characters and cannot be blank")
	case r.Reason != nil && !validText(*r.Reason, 1000):
		return fmt.Errorf("--reason requires valid text up to 1000 characters")
	case r.DeferDays != nil && (r.Choice != "defer" || *r.DeferDays < 1 || *r.DeferDays > 30):
		return fmt.Errorf("--defer-days requires --choice defer and 1–30 days")
	case r.ApplyLifecycle != "" && (r.Choice != "accept" || (r.ApplyLifecycle != "archived" && r.ApplyLifecycle != "parked")):
		return fmt.Errorf("--apply-lifecycle requires --choice accept and archived or parked")
	case r.ReviewAfterDays != nil && (r.ApplyLifecycle != "parked" || *r.ReviewAfterDays < 0 || *r.ReviewAfterDays > 3650):
		return fmt.Errorf("--review-after-days requires --apply-lifecycle parked and 0–3650 days")
	}
	return nil
}

func showDisposition(body json.RawMessage) error {
	var result struct {
		Receipt struct {
			ID     string `json:"disposition_id"`
			Topic  string `json:"topic_label"`
			Actor  string `json:"actor_kind"`
			Choice string
		}
		Action struct {
			ID      string `json:"action_id"`
			Outcome string
		}
		Effects  struct{ Status string }
		Replayed bool
	}
	if json.Unmarshal(body, &result) != nil || result.Receipt.ID == "" || result.Action.Outcome == "" {
		return fmt.Errorf("incomplete disposition response, retry with the same --operation-key")
	}
	switch getOutputFormat() {
	case "json":
		return nil
	case "yaml":
		var value any
		if err := yaml.Unmarshal(body, &value); err != nil {
			return err
		}
		fmt.Print(getFormatter().FormatRaw(value))
	default:
		r, a := result.Receipt, result.Action
		fmt.Printf("Decision %s  %s  %s (%s)\nAction %s  %s\n", r.ID, r.Topic, r.Choice, r.Actor, a.ID, a.Outcome)
		if result.Effects.Status != "" {
			fmt.Println("Effects", result.Effects.Status)
		}
		if result.Replayed {
			fmt.Println("Existing decision (replay)")
		}
	}
	return nil
}
