package secretscmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/sipeed/picoclaw/cmd/picoclaw/internal"
	"github.com/sipeed/picoclaw/pkg/secrets"
)

type deps struct {
	store *secrets.SecretStore
}

func NewSecretsCommand() *cobra.Command {
	var d deps

	cmd := &cobra.Command{
		Use:   "secrets",
		Short: "Manage secrets",
		PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := internal.LoadConfig()
			if err != nil {
				return fmt.Errorf("error loading config: %w", err)
			}

			d.store = secrets.NewSecretStore(cfg.WorkspacePath())
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error {
			return cmd.Help()
		},
	}

	storeFn := func() (*secrets.SecretStore, error) {
		if d.store == nil {
			return nil, fmt.Errorf("secret store is not initialized")
		}
		return d.store, nil
	}

	cmd.AddCommand(
		newListCommand(storeFn),
		newGetCommand(storeFn),
		newSetCommand(storeFn),
		newDeleteCommand(storeFn),
	)

	return cmd
}
