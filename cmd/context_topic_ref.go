package cmd

// Deeplink topic references, extracted from context.go (file-size ratchet,
// STOMPY-4100).

import (
	"fmt"
	"os"
	"strings"
)

// parseTopicRef parses a deeplink topic reference into project, topic, and version components.
// Supported formats:
//
//	"project/topic"        → project="project", topic="topic", version=""
//	"_global/topic"        → project="_global", topic="topic", version=""
//	"project/topic@v1.0"   → project="project", topic="topic", version="v1.0"
//	"plain_topic"          → project=projectFlag, topic="plain_topic", version=""
//	"plain_topic@v2"       → project=projectFlag, topic="plain_topic", version="v2"
//	"owner/project/topic"  → project="owner/project", topic="topic" (STOMPY-3476)
//
// Warn only if the flag names a different project or explicitly names a different owner.
func parseTopicRef(ref, projectFlag string) (project, topic, version string) {
	// The canonical sigil (@owner/project/topic) names the same address as
	// owner/project/topic; drop it before looking for the @version suffix.
	base := strings.TrimPrefix(ref, "@")
	// Split off version suffix (@version)
	if idx := strings.LastIndex(base, "@"); idx != -1 {
		version = base[idx+1:]
		base = base[:idx]
	}

	// A topic never holds '/' (STOMPY-1664), so two slashes are
	// owner/project/topic: the project keeps its owner (STOMPY-3476).
	if strings.Count(base, "/") >= 2 {
		idx := strings.LastIndex(base, "/")
		qualified := base[:idx]
		_, name, _ := strings.Cut(qualified, "/")
		flag := strings.TrimPrefix(projectFlag, "@")
		if flag != "" && flag != qualified && flag != name {
			fmt.Fprintf(os.Stderr, "warning: deeplink project %q overrides --project %q\n", base[:idx], projectFlag)
		}
		return base[:idx], base[idx+1:], version
	}

	// Check for project/topic deeplink syntax
	if idx := strings.Index(base, "/"); idx != -1 {
		dlProject := base[:idx]
		dlTopic := base[idx+1:]
		if projectFlag != "" && projectFlag != dlProject {
			fmt.Fprintf(os.Stderr, "warning: deeplink project %q overrides --project %q\n", dlProject, projectFlag)
		}
		return dlProject, dlTopic, version
	}

	// Plain topic — use projectFlag as-is
	return projectFlag, base, version
}

// resolveTopicRef parses a deeplink topic ref and resolves its project,
// falling back to getProject() (default project / STOMPY_PROJECT / error)
// ONLY when ref carries no project of its own (STOMPY-2528). A
// "project/topic" or "_global/topic" deeplink must never require -p — the
// ref already names its project — so getProject() is skipped entirely in
// that case rather than called up front and erroring out on a plain-topic
// requirement the deeplink didn't need.
func resolveTopicRef(ref string) (project, topic, version string, err error) {
	project, topic, version = parseTopicRef(ref, flagProject)
	// owner/project/topic is the most a ref can name (a topic cannot hold '/'):
	// more, or an empty part, is refused here rather than sent as a project
	// that 404s under a confusing name (STOMPY-3476).
	if owner, name, ok := strings.Cut(project, "/"); ok && (owner == "" || name == "" || strings.Contains(name, "/") || topic == "") {
		return "", "", "", fmt.Errorf("invalid deeplink %q: with an owner it is owner/project/topic (one handle, one project, one topic; a topic cannot contain '/')", ref)
	}
	if project != "" {
		return project, topic, version, nil
	}
	project, err = getProject()
	if err != nil {
		return "", "", "", err
	}
	return project, topic, version, nil
}
