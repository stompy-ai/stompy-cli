package cmd

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"github.com/stompy-ai/stompy-cli/internal/api"
)

var ticketLinkCmd = &cobra.Command{
	Use:   "link",
	Short: "Manage ticket links",
}

func linkSource(arg string) (string, int, error) { return projectTicket(arg) }

var ticketLinkAddCmd = &cobra.Command{
	Use:     "add <ticket-id>",
	Short:   "Link a ticket to another ticket or a context",
	Example: "  stompy ticket link add 7 --context rules --type requires --version v1.10",
	Args:    exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		target, _ := cmd.Flags().GetString("target")
		project, err := ticketProject(args[0], target)
		if err != nil {
			return err
		}
		id, err := resolveTicketID(project, args[0])
		if err != nil {
			return err
		}

		req, err := linkRequest(cmd, project)
		if err != nil {
			return err
		}

		resp, err := apiClient.AddLink(project, id, req)
		if err != nil {
			return err
		}

		if req.ContextLabel != "" {
			if resp.Kind != "context" || resp.LinkType != req.LinkType ||
				resp.ContextLabel != req.ContextLabel || resp.TicketID != id ||
				resp.ContextVersion != cmp.Or(req.ContextVersion, "latest") {
				return fmt.Errorf("server did not confirm the requested context link. Check ticket link list before retrying")
			}
			if format := getOutputFormat(); format == "json" || format == "yaml" {
				fmt.Print(getFormatter().FormatRaw(resp))
				return nil
			}
			fmt.Printf("Link created: #%d -[%s]-> %s@%s\n", resp.TicketID, resp.LinkType, resp.ContextLabel, resp.ContextVersion)
			return nil
		}
		if resp.LinkType != req.LinkType || resp.SourceID != id || resp.TargetID != req.TargetID {
			return fmt.Errorf("server did not confirm the requested ticket link. Check ticket link list before retrying")
		}
		if printJSON(resp) {
			return nil
		}
		fmt.Printf("Link created: #%d -[%s]-> #%d\n", resp.SourceID, resp.LinkType, resp.TargetID)
		return nil
	},
}

func linkRequest(cmd *cobra.Command, project string) (api.LinkCreate, error) {
	f := cmd.Flags()
	var req api.LinkCreate
	if f.Changed("target") == f.Changed("context") {
		return req, fmt.Errorf("provide exactly one of --target or --context")
	}
	req.LinkType, _ = f.GetString("type")
	// Topic edges call the same relation relates_to. Send the canonical
	// ticket spelling so older hosts and the receipt check agree.
	if req.LinkType == "relates_to" {
		req.LinkType = "related"
	}
	if f.Changed("context") {
		req.ContextLabel, _ = f.GetString("context")
		req.ContextVersion, _ = f.GetString("version")
		if strings.TrimSpace(req.ContextLabel) == "" {
			return req, fmt.Errorf("--context must be nonblank")
		}
		if f.Changed("version") && strings.TrimSpace(req.ContextVersion) == "" {
			return req, fmt.Errorf("--version must be nonblank")
		}
		if !slices.Contains([]string{"requires", "implements", "references", "updates", "related"}, req.LinkType) {
			return req, fmt.Errorf("invalid --type %q for --context (requires, implements, references, updates, related)", req.LinkType)
		}
	} else {
		ref, _ := f.GetString("target")
		id, err := resolveTicketID(project, ref)
		if err != nil {
			return req, err
		}
		req.TargetID = id
		if req.TargetID <= 0 {
			return req, fmt.Errorf("--target must be a positive ticket ID")
		}
		if f.Changed("version") {
			return req, fmt.Errorf("--version requires --context")
		}
		if !slices.Contains([]string{"blocks", "parent", "related", "duplicate"}, req.LinkType) {
			return req, fmt.Errorf("INVALID_LINK_TYPE: invalid --type %q for --target (blocks, parent, related, duplicate)", req.LinkType)
		}
	}
	return req, nil
}

var ticketLinkListCmd = &cobra.Command{
	Use:   "list <ticket-id>",
	Short: "List links for a ticket",
	Long:  "List links for a ticket. Use the displayed ticket:N or context:N link ID with ticket link remove. JSON and YAML expose kind and id separately.",
	Args:  exactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		project, id, err := linkSource(args[0])
		if err != nil {
			return err
		}

		links, err := apiClient.ListLinks(project, id)
		if err != nil {
			return err
		}

		if len(links) == 0 && getOutputFormat() != "json" {
			fmt.Println("No links found.")
			return nil
		}

		f := getFormatter()
		// json/yaml: pass the server's fields through (peer_*, direction,
		// relation, source_*/target_*) instead of flattening to columns.
		if of := getOutputFormat(); of == "json" || of == "yaml" {
			fmt.Print(f.FormatRaw(links))
			return nil
		}
		headers := []string{"LINK ID", "RELATION", "TICKET", "TITLE", "STATUS", "DIRECTION"}
		var rows [][]string
		for _, l := range links {
			row := linkRow(l)
			row[0] = cmp.Or(l.Kind, "ticket") + ":" + row[0]
			rows = append(rows, row)
		}

		fmt.Print(f.FormatTable(headers, rows))
		return nil
	},
}

var ticketLinkRemoveCmd = &cobra.Command{
	Use:     "remove <ticket-id> <link-id>",
	Short:   "Remove a link by ticket:N or context:N (bare N only when unambiguous)",
	Example: "  stompy ticket link remove 7 ticket:1\n  stompy ticket link remove 7 context:1",
	Args:    exactArgs(2),
	RunE: func(cmd *cobra.Command, args []string) error {
		project, ticketID, err := linkSource(args[0])
		if err != nil {
			return err
		}
		kind, number, typed := strings.Cut(args[1], ":")
		if !typed {
			number, kind = args[1], ""
		}
		linkID, err := strconv.Atoi(number)
		if err != nil || linkID < 1 || (typed && kind != "ticket" && kind != "context") {
			return fmt.Errorf("invalid link ID: %s", args[1])
		}

		if err := apiClient.RemoveLinkByKind(project, ticketID, linkID, kind); err != nil {
			return err
		}

		if printJSON(map[string]any{"ticket_id": ticketID, "id": linkID, "status": "removed"}) {
			return nil
		}
		fmt.Printf("Link %s removed from ticket #%d\n", args[1], ticketID)
		return nil
	},
}

func init() {
	ticketLinkAddCmd.Flags().String("target", "", "Target ticket ID or URL (instead of --context)")
	ticketLinkAddCmd.Flags().String("context", "", "Context label (instead of --target)")
	ticketLinkAddCmd.Flags().String("version", "", "Exact context version (default latest)")
	ticketLinkAddCmd.Flags().String("type", "", "Ticket: blocks, parent, related, duplicate. Context: requires, implements, references, updates, related. Both accept relates_to as an alias for related.")

	ticketLinkCmd.AddCommand(ticketLinkAddCmd)
	ticketLinkCmd.AddCommand(ticketLinkListCmd)
	ticketLinkCmd.AddCommand(ticketLinkRemoveCmd)
	ticketCmd.AddCommand(ticketLinkCmd)
}

// linkRow renders the counterpart end of a link. Backends >= 0.8.13 send
// peer_*; for older ones it falls back to the (ListLinks-normalized)
// target id and prints title/status only when they are known to describe it.
func linkRow(l api.TicketLinkResp) []string {
	if l.Kind == "context" {
		rel := l.Relation
		if rel == "" {
			rel = l.LinkType
		}
		return []string{fmt.Sprintf("%d", l.ID), rel, "-", fmt.Sprintf("%s@%s", l.ContextLabel, l.ContextVersion), "-", l.Direction}
	}
	if l.PeerID != 0 {
		rel := l.Relation
		if rel == "" {
			rel = l.LinkType
		}
		return []string{fmt.Sprintf("%d", l.ID), rel, fmt.Sprintf("%d", l.PeerID), l.PeerTitle, l.PeerStatus, l.Direction}
	}
	title, status := l.TargetTitle, l.TargetStatus
	if l.LegacyReversed {
		title, status = "", ""
	}
	return []string{fmt.Sprintf("%d", l.ID), l.LinkType, fmt.Sprintf("%d", l.TargetID), title, status, ""}
}
