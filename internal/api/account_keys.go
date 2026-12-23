package api

import (
	"fmt"
	"net/http"
	"regexp"
)

type KeyChoice struct {
	Address string
	Ref     string
}

func (c *Client) AccountKeyRefs(addresses []string) ([]string, error) {
	var result struct{ Projects []KeyChoice }
	if err := c.Get("/account-keys/projects", nil, &result); err != nil {
		return nil, err
	}
	refs := make([]string, 0, len(addresses))
	seen := map[string]bool{}
	for _, address := range addresses {
		var ref string
		for _, project := range result.Projects {
			if address != project.Address {
				continue
			}
			if ref != "" {
				return nil, fmt.Errorf("ambiguous project address %q", address)
			}
			ref = project.Ref
		}
		if ref == "" || seen[ref] {
			return nil, fmt.Errorf("choose a distinct accessible project address for %q", address)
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
	_, _, err := c.do(http.MethodDelete, "/account-keys/"+id, nil, nil, false)
	return err
}
