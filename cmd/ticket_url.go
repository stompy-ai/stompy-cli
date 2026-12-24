package cmd

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"unicode"
)

// Match the handle grammar before an invalid owner can become an unqualified request.
var ticketOwner = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9-]{1,37}[a-zA-Z0-9]$|^[^@\s/?#&%]{1,64}@[^@\s/?#&%]{1,190}\.[a-zA-Z]{2,24}$`)

// Read an address, never its credentials or origin. Requests still use the configured API.
func ticketAddress(arg string) (string, string, error) {
	s := strings.TrimSpace(arg)
	if !strings.Contains(s, "://") {
		return "", s, nil
	}
	invalid := fmt.Errorf("invalid ticket URL: expected a Stompy ticket link")
	u, err := url.Parse(s)
	if err != nil || u.User != nil || u.Scheme != "https" {
		return "", "", invalid
	}
	switch strings.ToLower(u.Host) {
	case "www.stompy.ai", "stompy.ai", "staging.stompy.ai":
	default:
		return "", "", invalid
	}
	parts := strings.Split(strings.TrimSuffix(strings.TrimPrefix(u.EscapedPath(), "/"), "/"), "/")
	for i, v := range parts {
		value, e := url.PathUnescape(v)
		if e != nil || value == "" || value == "." || value == ".." || strings.TrimSpace(value) != value || strings.ContainsAny(value, "/\\") || strings.IndexFunc(value, unicode.IsControl) >= 0 {
			return "", "", invalid
		}
		parts[i] = value
	}
	var owner, project, ref string
	switch {
	case len(parts) == 4 && strings.HasPrefix(parts[0], "@") && parts[2] == "t":
		owner, project, ref = parts[0][1:], parts[1], parts[3]
		if owner == "" || strings.Contains(owner, "@") {
			return "", "", invalid
		}
	case len(parts) == 5 && parts[0] == "dashboard" && parts[1] == "projects" && parts[3] == "tickets":
		project, ref = parts[2], parts[4]
		query, e := url.ParseQuery(u.RawQuery)
		if e != nil {
			return "", "", invalid
		}
		if homes, ok := query["home"]; ok {
			if len(homes) != 1 || homes[0] == "" {
				return "", "", invalid
			}
			owner = homes[0]
		}
	default:
		return "", "", invalid
	}
	if owner != "" {
		switch strings.ToLower(owner) {
		case "admin", "api", "www", "staging", "global", "public", "postgres", "root", "system", "template0", "template1", "neon", "neondb":
			return "", "", invalid
		}
		if len(owner) > 254 || !ticketOwner.MatchString(owner) {
			return "", "", invalid
		}
		project = owner + "/" + project
	}
	return project, ref, nil
}

// Like context recall, a link supplies its own project, including the owner.
// Conflicting explicit addresses are refused before any read or mutation.
func ticketProject(args ...string) (string, error) {
	var address string
	for _, arg := range args {
		scope, _, err := ticketAddress(arg)
		if err != nil {
			return "", err
		}
		if scope == "" {
			continue
		}
		if address != "" && scope != address {
			return "", fmt.Errorf("ticket links name different projects %q and %q", address, scope)
		}
		address = scope
	}
	if address == "" {
		return getProject()
	}
	if rootCmd.PersistentFlags().Changed("project") {
		p, err := getProject()
		if err != nil {
			return "", err
		}
		flag := strings.TrimPrefix(p, "@")
		_, name, _ := strings.Cut(address, "/")
		if flag != address && flag != name {
			return "", fmt.Errorf("ticket URL names %q but --project names %q", address, p)
		}
	}
	return address, nil
}
