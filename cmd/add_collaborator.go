package cmd

import (
	"context"

	"github.com/MilesChou/gh-auth-app/internal/ghapi"
	"github.com/google/go-github/v84/github"
	"github.com/spf13/cobra"
)

var addCollaboratorCmd = &cobra.Command{
	Use:   "add-collaborator",
	Short: "Add a collaborator to a repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		repo, _ := cmd.Flags().GetString("repo")
		user, _ := cmd.Flags().GetString("user")
		permission, _ := cmd.Flags().GetString("permission")

		params := map[string]string{
			"repo":       repo,
			"user":       user,
			"permission": permission,
		}

		return runAction("add-collaborator", params, func(ctx context.Context, client *github.Client) (string, error) {
			owner, name, err := ghapi.ParseRepo(repo)
			if err != nil {
				return "", err
			}

			return ghapi.AddCollaborator(ctx, client, owner, name, user, permission)
		})
	},
}

func init() {
	addCollaboratorCmd.Flags().String("repo", "", "repository (owner/repo) (required)")
	addCollaboratorCmd.Flags().String("user", "", "GitHub username (required)")
	addCollaboratorCmd.Flags().String("permission", "push", "permission level (pull/push/admin)")
	_ = addCollaboratorCmd.MarkFlagRequired("repo")
	_ = addCollaboratorCmd.MarkFlagRequired("user")

	rootCmd.AddCommand(addCollaboratorCmd)
}
