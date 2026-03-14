package cmd

import (
	"context"
	"fmt"

	"github.com/MilesChou/gh-auth-app/internal/ghapi"
	"github.com/google/go-github/v84/github"
	"github.com/spf13/cobra"
)

var mergePRCmd = &cobra.Command{
	Use:   "merge-pr",
	Short: "Merge a pull request",
	RunE: func(cmd *cobra.Command, args []string) error {
		repo, _ := cmd.Flags().GetString("repo")
		pr, _ := cmd.Flags().GetInt("pr")
		method, _ := cmd.Flags().GetString("method")

		params := map[string]string{
			"repo":   repo,
			"pr":     fmt.Sprintf("%d", pr),
			"method": method,
		}

		return runAction("merge-pr", params, func(ctx context.Context, client *github.Client) (string, error) {
			owner, name, err := ghapi.ParseRepo(repo)
			if err != nil {
				return "", err
			}

			return ghapi.MergePR(ctx, client, owner, name, pr, method)
		})
	},
}

func init() {
	mergePRCmd.Flags().String("repo", "", "repository (owner/repo) (required)")
	mergePRCmd.Flags().Int("pr", 0, "pull request number (required)")
	mergePRCmd.Flags().String("method", "merge", "merge method (merge/squash/rebase)")
	_ = mergePRCmd.MarkFlagRequired("repo")
	_ = mergePRCmd.MarkFlagRequired("pr")

	rootCmd.AddCommand(mergePRCmd)
}
