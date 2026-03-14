package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/bradleyfalzon/ghinstallation/v2"
	"github.com/google/go-github/v84/github"
)

type GitHubAppAuth struct {
	AppID          int64
	PrivateKeyPath string
	InstallationID int64
	Repositories   []string
	Permissions    map[string]string
}

func (a *GitHubAppAuth) NewClient(ctx context.Context) (*github.Client, error) {
	itr, err := ghinstallation.NewKeyFromFile(http.DefaultTransport, a.AppID, a.InstallationID, a.PrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("creating installation transport: %w", err)
	}

	if len(a.Repositories) > 0 || len(a.Permissions) > 0 {
		opts := &github.InstallationTokenOptions{}

		if len(a.Repositories) > 0 {
			opts.Repositories = a.Repositories
		}

		if len(a.Permissions) > 0 {
			perms, err := mapToPermissions(a.Permissions)
			if err != nil {
				return nil, fmt.Errorf("parsing permissions: %w", err)
			}
			opts.Permissions = perms
		}

		itr.InstallationTokenOptions = opts
	}

	return github.NewClient(&http.Client{Transport: itr}), nil
}

func mapToPermissions(m map[string]string) (*github.InstallationPermissions, error) {
	data, err := json.Marshal(m)
	if err != nil {
		return nil, err
	}

	var perms github.InstallationPermissions
	if err := json.Unmarshal(data, &perms); err != nil {
		return nil, err
	}

	return &perms, nil
}
