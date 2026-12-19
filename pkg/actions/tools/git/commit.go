package git

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/styles"
)

// ActionRefCommits completes commits reachable by given ref
//
//	00 (commit message)
//	01 (commit message)
func ActionRefCommits(ref string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		limit := 100
		args := []string{"log", "--no-notes", "--first-parent", "--pretty=tformat:%h%x09%<(64,trunc)%s", "--max-count", strconv.Itoa(limit), ref}
		return carapace.ActionExecCommand("git", args...)(func(output []byte) carapace.Action {
			return carapace.ActionValuesDescribed(parseRefCommits(string(output), limit)...).Prefix(ref + "~").Style(styles.Git.Commit)
		})
	}).Tag("ref commits")
}

// ActionRefParents completes parents of given ref
//
//	1 (7aca3ebc)
//	2 (4f4f9e93)
func ActionRefParents(ref string) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		args := []string{"log", "--no-notes", "--pretty=%P", "--max-count", "1", ref}
		return carapace.ActionExecCommand("git", args...)(func(output []byte) carapace.Action {
			vals := make([]string, 0)
			for index, field := range strings.Fields(string(output)) {
				vals = append(vals, strconv.Itoa(index+1), field)
			}
			return carapace.ActionValuesDescribed(vals...).Prefix(ref + "^").Style(styles.Git.Commit)
		})
	}).Tag("parent commits")
}

// ActionRecentCommits completes recent commits
//
//	123456A ((refname) commit message)
//	123456B ((refname) commit message)
func ActionRecentCommits(limit int) carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		args := []string{"log", "--exclude=refs/notes/*", "--all", "--no-merges", "--pretty=tformat:%h%x09%<(64,trunc)%s", "--max-count", strconv.Itoa(limit)}
		return carapace.ActionExecCommand("git", args...)(func(output []byte) carapace.Action {
			return carapace.ActionValuesDescribed(parseRecentCommits(string(output))...).Style(styles.Git.Commit)
		})
	}).Tag("recent commits")
}

func parseRefCommits(output string, limit int) []string {
	width := len(strconv.Itoa(max(limit-1, 0)))
	vals := make([]string, 0)
	index := 0
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		hash, subject, ok := strings.Cut(line, "\t")
		if !ok || hash == "" {
			continue
		}
		vals = append(vals, fmt.Sprintf("%0*d", width, index), strings.TrimSpace(subject))
		index++
	}
	return vals
}

func parseRecentCommits(output string) []string {
	vals := make([]string, 0)
	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			continue
		}
		hash, subject, ok := strings.Cut(line, "\t")
		if !ok || hash == "" {
			continue
		}
		vals = append(vals, hash, strings.TrimSpace(subject))
	}
	return vals
}
