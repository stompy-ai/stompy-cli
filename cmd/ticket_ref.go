package cmd

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var prefixedTicketRef = regexp.MustCompile(`(?i)^([a-z][a-z0-9_]*)-([0-9]+)/?$`)

func parseTicketRef(arg string) (int, string, error) {
	_, s, err := ticketAddress(arg)
	if err != nil {
		return 0, "", err
	}
	return parseTicketNumber(s)
}

func parseTicketNumber(s string) (int, string, error) {
	if n, err := strconv.Atoi(s); err == nil {
		if n <= 0 {
			return 0, "", fmt.Errorf("ticket ID must be a positive integer")
		}
		return n, "", nil
	}
	m := prefixedTicketRef.FindStringSubmatch(s)
	if m == nil {
		return 0, "", fmt.Errorf("invalid ticket ID %q: use 42, PREFIX-42 or the ticket URL", s)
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
func resolveTicketID(project, arg string) (int, error) {
	scope, ref, err := ticketAddress(arg)
	if err != nil {
		return 0, err
	}
	id, display, err := parseTicketNumber(ref)
	if err != nil {
		return 0, err
	}
	if scope != "" && scope != project {
		ticket, err := apiClient.GetTicketByRef(project, ticketLookupURL(arg))
		if err != nil {
			return 0, fmt.Errorf("cannot verify ticket URL for %q in %q: %w", scope, project, err)
		}
		if ticket.ID != id {
			return 0, fmt.Errorf("server did not confirm ticket %d in %q", id, project)
		}
		return id, nil
	}
	if display == "" {
		return id, nil
	}
	t, err := apiClient.GetTicket(project, id)
	if err != nil {
		return 0, fmt.Errorf("could not verify %s in project %s (%v); use the numeric ID %d or pass -p for its project", display, project, err, id)
	}
	if t.DisplayID == "" {
		return 0, fmt.Errorf("project %s has no ticket prefix, so %s cannot be checked against it; use the numeric ID %d", project, display, id)
	}
	if !strings.EqualFold(t.DisplayID, display) {
		return 0, fmt.Errorf("%s is not a ticket of project %s (its ticket %d is %s); pass -p for its project or use the numeric ID", display, project, id, t.DisplayID)
	}
	return id, nil
}

// projectTicket resolves the -p project and a positional ticket reference in it.
func projectTicket(arg string) (string, int, error) {
	project, err := ticketProject(arg)
	if err != nil {
		return "", 0, err
	}
	id, err := resolveTicketID(project, arg)
	return project, id, err
}
