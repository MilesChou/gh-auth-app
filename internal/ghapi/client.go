package ghapi

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/go-github/v84/github"
)

func ParseRepo(repo string) (owner, name string, err error) {
	parts := strings.SplitN(repo, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("invalid repo format %q, expected owner/repo", repo)
	}

	return parts[0], parts[1], nil
}

func CreateRepo(ctx context.Context, client *github.Client, org, name, visibility, description string) (string, error) {
	repo := &github.Repository{
		Name:        github.Ptr(name),
		Visibility:  github.Ptr(visibility),
		Description: github.Ptr(description),
	}

	created, _, err := client.Repositories.Create(ctx, org, repo)
	if err != nil {
		return "", fmt.Errorf("creating repo: %w", err)
	}

	return created.GetFullName(), nil
}

func MergePR(ctx context.Context, client *github.Client, owner, repo string, number int, method string) (string, error) {
	opts := &github.PullRequestOptions{
		MergeMethod: method,
	}

	result, _, err := client.PullRequests.Merge(ctx, owner, repo, number, "", opts)
	if err != nil {
		return "", fmt.Errorf("merging PR: %w", err)
	}

	return result.GetMessage(), nil
}

func CreateTag(ctx context.Context, client *github.Client, owner, repo, tag, sha, message string) (string, error) {
	if sha == "" {
		repository, _, err := client.Repositories.Get(ctx, owner, repo)
		if err != nil {
			return "", fmt.Errorf("getting repo info: %w", err)
		}

		branch, _, err := client.Repositories.GetBranch(ctx, owner, repo, repository.GetDefaultBranch(), 0)
		if err != nil {
			return "", fmt.Errorf("getting default branch: %w", err)
		}

		sha = branch.GetCommit().GetSHA()
	}

	if message != "" {
		created, _, err := client.Git.CreateTag(ctx, owner, repo, github.CreateTag{
			Tag:     tag,
			Message: message,
			Object:  sha,
			Type:    "commit",
		})
		if err != nil {
			return "", fmt.Errorf("creating tag object: %w", err)
		}

		sha = created.GetSHA()
	}

	_, _, err := client.Git.CreateRef(ctx, owner, repo, github.CreateRef{
		Ref: "refs/tags/" + tag,
		SHA: sha,
	})
	if err != nil {
		return "", fmt.Errorf("creating tag ref: %w", err)
	}

	return fmt.Sprintf("%s/%s@%s", owner, repo, tag), nil
}

func AddCollaborator(ctx context.Context, client *github.Client, owner, repo, user, permission string) (string, error) {
	opts := &github.RepositoryAddCollaboratorOptions{
		Permission: permission,
	}

	_, _, err := client.Repositories.AddCollaborator(ctx, owner, repo, user, opts)
	if err != nil {
		return "", fmt.Errorf("adding collaborator: %w", err)
	}

	return fmt.Sprintf("%s added to %s/%s with %s permission", user, owner, repo, permission), nil
}
