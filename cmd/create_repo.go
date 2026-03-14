package cmd

import (
	"context"

	"github.com/MilesChou/gh-auth-app/internal/ghapi"
	"github.com/google/go-github/v84/github"
	"github.com/spf13/cobra"
)

var createRepoCmd = &cobra.Command{
	Use:   "create-repo",
	Short: "Create a new GitHub repository",
	RunE: func(cmd *cobra.Command, args []string) error {
		name, _ := cmd.Flags().GetString("name")
		visibility, _ := cmd.Flags().GetString("visibility")
		description, _ := cmd.Flags().GetString("description")
		org, _ := cmd.Flags().GetString("org")

		params := map[string]string{
			"name":       name,
			"visibility": visibility,
		}
		if description != "" {
			params["description"] = description
		}
		if org != "" {
			params["org"] = org
		}

		return runAction("create-repo", params, func(ctx context.Context, client *github.Client) (string, error) {
			return ghapi.CreateRepo(ctx, client, org, name, visibility, description)
		})
	},
}

func init() {
	createRepoCmd.Flags().String("name", "", "repository name (required)")
	createRepoCmd.Flags().String("visibility", "private", "repository visibility (public/private/internal)")
	createRepoCmd.Flags().String("description", "", "repository description")
	createRepoCmd.Flags().String("org", "", "organization name (omit for user repo)")
	_ = createRepoCmd.MarkFlagRequired("name")

	rootCmd.AddCommand(createRepoCmd)
}
