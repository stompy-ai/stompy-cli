package api

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
)

type KeyChoice struct {
	Address string
	Ref     string
}

// AccountKeyRefs binds visible addresses to the current picker snapshot. A
// bare personal row needs /auth/me only to disambiguate or qualify its owner.
func (c *Client) AccountKeyRefs(addresses []string) ([]string, error) {
	var result struct{ Projects []KeyChoice }
	if err := c.Get("/account-keys/projects", nil, &result); err != nil {
		return nil, err
	}
	byName := make(map[string][]KeyChoice)
	byAddress := make(map[string]KeyChoice)
	for _, p := range result.Projects {
		if p.Address == "" || p.Ref == "" {
			return nil, fmt.Errorf("incomplete project picker response")
		}
		address := strings.TrimPrefix(p.Address, "@")
		if _, dup := byAddress[address]; dup {
			return nil, fmt.Errorf("ambiguous project address %q", address)
		}
		byAddress[address] = p
		_, name, qualified := splitOwner(p.Address)
		if !qualified {
			name = p.Address
		}
		byName[name] = append(byName[name], p)
	}

	var me struct{ Handle string }
	refs := make([]string, 0, len(addresses))
	seen := map[string]bool{}
	for _, address := range addresses {
		owner, name, qualified := splitOwner(address)
		if !qualified {
			name = address
		}
		project, found := byAddress[strings.TrimPrefix(address, "@")]
		candidates := byName[name]
		_, personal := byAddress[name]
		if personal && ((qualified && !found) || (!qualified && len(candidates) > 1)) && me.Handle == "" {
			if err := c.Get("/auth/me", nil, &me); err != nil {
				return nil, err
			}
			if me.Handle == "" {
				return nil, fmt.Errorf("could not verify your project handle")
			}
		}
		if !qualified && len(candidates) > 1 {
			options := make([]string, 0, len(candidates))
			for _, p := range candidates {
				if p.Address == name {
					p.Address = "@" + me.Handle + "/" + name
				}
				options = append(options, p.Address)
			}
			return nil, fmt.Errorf("ambiguous project %q, choose one of %s", address, strings.Join(options, ", "))
		}
		if qualified && !found && personal && owner != "" && owner == me.Handle {
			project, found = byAddress[name]
		}
		if !qualified && !found && len(candidates) == 1 {
			return nil, fmt.Errorf("use the shared project address %q", candidates[0].Address)
		}
		if !found || (!qualified && strings.HasPrefix(address, "@")) {
			return nil, fmt.Errorf("project %q not found", address)
		}
		ref := project.Ref
		if seen[ref] {
			return nil, fmt.Errorf("choose a distinct accessible project for %q", address)
		}
		seen[ref] = true
		refs = append(refs, ref)
	}
	return refs, nil
}

type AccountKey struct {
	ID, Name, Access, Scope, Status string
	Projects                        []KeyChoice
	ExpiresAt                       string `json:"expires_at"`
}

var accountKeyID = regexp.MustCompile("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$")

func (c *Client) RevokeAccountKey(id string) error {
	if !accountKeyID.MatchString(id) {
		return fmt.Errorf("expected a key ID from stompy account-key list")
	}
	_, _, err := c.Do(http.MethodDelete, "/account-keys/"+id, nil, nil)
	return err
}

// Only the two public refusal fields may be displayed. Reject a misplaced
// credential even if the server returned it in a structured error.
func accountKeyRefusal(status int, body []byte) *APIError {
	code, message := nestedDetail(body)
	if code == "" || message == "" {
		return nil
	}
	for _, prefix := range []string{"sak_", "spk_"} {
		if strings.Contains(code, prefix) || strings.Contains(message, prefix) {
			return &APIError{StatusCode: status, Message: http.StatusText(status)}
		}
	}
	return &APIError{StatusCode: status, ErrorCode: code, Message: message}
}

// Fall back to local advice for unstructured mint errors.
func accountMintError(status int) error {
	msg := http.StatusText(status)
	switch status {
	case 401, 403:
		msg = "sign in with stompy login to manage keys"
	case 409:
		msg = "check the key limit and current project access before trying again"
	case 422:
		msg = "check the key name, project selection and expiry"
	default:
		msg += ". " + uncertainWrite
	}
	return &APIError{StatusCode: status, Message: msg}
}
