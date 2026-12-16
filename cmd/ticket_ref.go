package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// A ticket reference is a number, PREFIX-n, or a ticket URL ending in /t/PREFIX-n:
// the forms MCP accepts and the board and ticket URLs print (STOMPY-4192).
var prefixedTicketRef = regexp.MustCompile(`(?i)^(?:https?://\S*/t/)?([a-z][a-z0-9_]*)-([0-9]+)/?$`)

func parseTicketRef(arg string) (int, string, error) {
	s := strings.TrimSpace(arg)
	if n, err := strconv.Atoi(s); err == nil {
		if n <= 0 {
			return 0, "", fmt.Errorf("ticket ID must be a positive integer")
		}
		return n, "", nil
	}
	m := prefixedTicketRef.FindStringSubmatch(s)
	if m == nil {
		return 0, "", fmt.Errorf("invalid ticket ID %q: use 42, PREFIX-42 or the ticket URL", arg)
	}
	n, err := strconv.Atoi(m[2])
	if err != nil || n <= 0 {
		return 0, "", fmt.Errorf("ticket ID must be a positive integer")
	}
	return n, strings.ToUpper(m[1]) + "-" + m[2], nil
}

// resolveTicketID returns the numeric id for a reference in project. A prefixed
// reference is used only when the project's ticket with that number reports that
// display_id, so OTHER-12 never acts on ticket 12 of the project -p names.
// minimal: verified by one extra read; revisit when REST resolves ticket refs
// server-side as MCP does (coerce_ticket_ref).
func resolveTicketID(project, arg string) (int, error) {
	id, display, err := parseTicketRef(arg)
	if err != nil || display == "" {
		return id, err
	}
	t, err := apiClient.GetTicket(project, id)
	if err != nil {
		return 0, fmt.Errorf("could not verify %s in project %s (%v); use the numeric ID %d or pass -p for its project", display, project, err, id)
	}
	if t.DisplayID == "" {
		return 0, fmt.Errorf("this server does not report ticket prefixes yet, so %s cannot be checked against project %s; use the numeric ID %d", display, project, id)
	}
	if !strings.EqualFold(t.DisplayID, display) {
		return 0, fmt.Errorf("%s is not a ticket of project %s (its ticket %d is %s); pass -p for its project or use the numeric ID", display, project, id, t.DisplayID)
	}
	return id, nil
}

// projectTicket resolves the -p project and a positional ticket reference in it.
func projectTicket(arg string) (string, int, error) {
	project, err := getProject()
	if err != nil {
		return "", 0, err
	}
	id, err := resolveTicketID(project, arg)
	return project, id, err
}
