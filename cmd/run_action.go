package cmd

import (
	"context"
	"fmt"
	"time"

	"github.com/MilesChou/gh-auth-app/config"
	"github.com/MilesChou/gh-auth-app/internal/auth"
	"github.com/MilesChou/gh-auth-app/internal/confirm"
	"github.com/google/go-github/v84/github"
)

func runAction(action string, params map[string]string, fn func(ctx context.Context, client *github.Client) (string, error)) error {
	ctx := context.Background()

	cfg, err := config.Load(configPath)
	if err != nil {
		emitEvent(Event{Event: "error", Action: action, Message: err.Error()})
		return err
	}

	if !autoApprove {
		confirmer := &confirm.Confirmer{
			BotToken: cfg.Telegram.BotToken,
			ChatID:   cfg.Telegram.ChatID,
			Timeout:  time.Duration(cfg.Confirmation.TimeoutSeconds) * time.Second,
		}

		emitEvent(Event{Event: "pending", Action: action, Params: params, Message: "Waiting for Telegram confirmation..."})

		result, err := confirmer.RequestConfirmation(ctx, action, params)
		if err != nil {
			emitEvent(Event{Event: "timeout", Action: action, Message: err.Error()})
			return err
		}

		if !result.Confirmed {
			emitEvent(Event{Event: "cancelled", Action: action, Message: fmt.Sprintf("Denied by %s", result.User)})
			return fmt.Errorf("cancelled by user")
		}

		emitEvent(Event{Event: "confirmed", Action: action, Message: fmt.Sprintf("Confirmed by %s", result.User)})
	}

	appAuth := &auth.GitHubAppAuth{
		AppID:          cfg.GitHub.AppID,
		PrivateKeyPath: cfg.GitHub.PrivateKeyPath,
		InstallationID: cfg.GitHub.InstallationID,
		Repositories:   cfg.GitHub.Repositories,
		Permissions:    cfg.GitHub.Permissions,
	}

	client, err := appAuth.NewClient(ctx)
	if err != nil {
		emitEvent(Event{Event: "error", Action: action, Message: err.Error()})
		return err
	}

	result, err := fn(ctx, client)
	if err != nil {
		emitEvent(Event{Event: "error", Action: action, Message: err.Error()})
		return err
	}

	emitEvent(Event{Event: "success", Action: action, Result: result, Message: result})
	return nil
}
