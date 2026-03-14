package cmd

import (
	"context"

	"github.com/MilesChou/gh-auth-app/internal/ghapi"
	"github.com/google/go-github/v84/github"
	"github.com/spf13/cobra"
)

var createTagCmd = &cobra.Command{
	Use:   "create-tag",
	Short: "Create a tag on a repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		repo, _ := cmd.Flags().GetString("repo")
		tag, _ := cmd.Flags().GetString("tag")
		sha, _ := cmd.Flags().GetString("sha")
		message, _ := cmd.Flags().GetString("message")

		params := map[string]string{
			"repo": repo,
			"tag":  tag,
		}
		if sha != "" {
			params["sha"] = sha
		}
		if message != "" {
			params["message"] = message
		}

		return runAction("create-tag", params, func(ctx context.Context, client *github.Client) (string, error) {
			owner, name, err := ghapi.ParseRepo(repo)
			if err != nil {
				return "", err
			}

			return ghapi.CreateTag(ctx, client, owner, name, tag, sha, message)
		})
	},
}

func init() {
	createTagCmd.Flags().String("repo", "", "repository (owner/repo) (required)")
	createTagCmd.Flags().String("tag", "", "tag name (required)")
	createTagCmd.Flags().String("sha", "", "commit SHA (defaults to HEAD of default branch)")
	createTagCmd.Flags().String("message", "", "tag message (creates annotated tag if provided)")
	_ = createTagCmd.MarkFlagRequired("repo")
	_ = createTagCmd.MarkFlagRequired("tag")

	rootCmd.AddCommand(createTagCmd)
}
