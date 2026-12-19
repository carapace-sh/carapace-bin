// package docker contains docker related actions
package docker

import (
	"fmt"
	"net/url"

	"strings"

	"github.com/carapace-sh/carapace"
	"github.com/carapace-sh/carapace-bin/pkg/styles"
	"github.com/carapace-sh/carapace/pkg/uid"
)

// Uid TODO experimental
func Uid(host string, opts ...string) func(s string, uc uid.Context) (*url.URL, error) {
	return func(s string, uc uid.Context) (*url.URL, error) {
		if length := len(opts); length%2 != 0 {
			return nil, fmt.Errorf("invalid amount of arguments [docker.Uid]: %v", length)
		}

		uid := &url.URL{
			Scheme: "docker",
			Host:   host,
			Path:   s,
		}
		values := uid.Query()
		if e := uc.Getenv("DOCKER_HOST"); e != "" {
			values.Add("DOCKER_HOST", e)
		}
		for i := 0; i < len(opts); i += 2 {
			if opts[i+1] != "" { // implicitly skip empty values
				values.Add(opts[i], opts[i+1])
			}
		}
		uid.RawQuery = values.Encode()

		return uid, nil
	}
}

// ActionRepositories completes repository names
//
//	alpine
//	bash
func ActionRepositories() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionExecCommand("docker", "images", "--format", "{{.Repository}}")(func(output []byte) carapace.Action {
			vals := strings.Split(string(output), "\n")
			return carapace.ActionValues(vals[:len(vals)-1]...)
		})
	}).Tag("repositories")
}

// ActionRepositoryTags completes repository names and tags separately
//
//	alpine:latest
//	bash:latest
func ActionRepositoryTags() carapace.Action {
	return carapace.ActionCallback(func(c carapace.Context) carapace.Action {
		return carapace.ActionExecCommand("docker", "image", "ls", "--format", "{{.Repository}}:{{.Tag}}", "--filter", "dangling=false")(func(output []byte) carapace.Action {
			return repositoryTagsAction(string(output), c)
		}).Style(styles.Docker.Image)
	})
}

func repositoryTagsAction(output string, c carapace.Context) carapace.Action {
	reposWithColon := make([]string, 0)
	seenRepo := make(map[string]struct{})
	tagsByRepo := make(map[string][]string)

	for line := range strings.SplitSeq(output, "\n") {
		line = strings.TrimSpace(line)
		idx := strings.LastIndex(line, ":")
		if idx <= 0 || idx == len(line)-1 {
			continue
		}
		repo, tag := line[:idx], line[idx+1:]
		if _, exists := seenRepo[repo]; !exists {
			seenRepo[repo] = struct{}{}
			reposWithColon = append(reposWithColon, repo+":")
		}
		tagsByRepo[repo] = append(tagsByRepo[repo], tag)
	}

	if last := strings.LastIndex(c.Value, ":"); last >= 0 {
		repoPart := c.Value[:last]
		lowerValue := strings.ToLower(c.Value)
		matchingRepos := make([]string, 0)
		for _, repo := range reposWithColon {
			if strings.HasPrefix(strings.ToLower(repo), lowerValue) && repo != c.Value {
				matchingRepos = append(matchingRepos, repo)
			}
		}

		if tags, ok := tagsByRepo[repoPart]; ok {
			tagCtx := c
			tagCtx.Value = c.Value[last+1:]
			tagAction := carapace.ActionValues(tags...).Tag("tags").Invoke(tagCtx).Prefix(repoPart + ":").ToA()

			if len(matchingRepos) > 0 {
				return carapace.Batch(
					tagAction,
					carapace.ActionValues(matchingRepos...).NoSpace(':').Tag("repositories"),
				).ToA()
			}
			return tagAction
		}
		return carapace.ActionValues(matchingRepos...).NoSpace(':').Tag("repositories")
	}

	return carapace.ActionValues(reposWithColon...).NoSpace(':').Tag("repositories")
}
