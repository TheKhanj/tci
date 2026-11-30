package app

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"sync"

	"github.com/thekhanj/tci/internal/config"
	"github.com/thekhanj/tci/internal/panel"
)

func GetAccountPanel(
	ctx context.Context,
	api *panel.Api,
	username string,
	acc config.Account,
) (panel.Panel, error) {
	session, err := NewAccountSession(ctx, username, acc)
	if err != nil {
		return panel.Panel{}, err
	}

	return api.Get(ctx, session)
}

func GetPanels(
	ctx context.Context,
	cfg config.Config,
) ([]panel.Panel, error) {
	api, err := panel.NewApi()
	if err != nil {
		return nil, fmt.Errorf("create panel API: %w", err)
	}
	defer api.Close()

	usernames := make([]string, 0, len(cfg.Accounts))
	for username := range cfg.Accounts {
		usernames = append(usernames, username)
	}
	sort.Strings(usernames)

	panels := make([]panel.Panel, 0, len(usernames))

	var wg sync.WaitGroup

	panels = make([]panel.Panel, len(usernames))
	errs := make([]error, len(usernames))

	for i, username := range usernames {
		wg.Add(1)

		go func(i int, username string) {
			defer wg.Done()

			p, err := GetAccountPanel(
				ctx,
				api,
				username,
				cfg.Accounts[username],
			)
			if err != nil {
				errs[i] = fmt.Errorf("account %s: %w", username, err)
				return
			}

			panels[i] = p
		}(i, username)
	}

	wg.Wait()

	var resultErrs []error
	for _, err := range errs {
		if err != nil {
			resultErrs = append(resultErrs, err)
		}
	}

	if len(resultErrs) > 0 {
		return nil, errors.Join(resultErrs...)
	}

	return panels, nil
}
