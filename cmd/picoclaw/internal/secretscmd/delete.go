package secretscmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/sipeed/picoclaw/pkg/secrets"
)

func newDeleteCommand(storeFn func() (*secrets.SecretStore, error)) *cobra.Command {
	return &cobra.Command{
		Use:     "delete <key>",
		Short:   "Remove a secret from the store",
		Example: "picoclaw secrets delete VIDITREND_TOKEN",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			store, err := storeFn()
			if err != nil {
				return err
			}

			deleted, err := store.Delete(args[0])
			if err != nil {
				return fmt.Errorf("failed to delete secret: %w", err)
			}

			if !deleted {
				return fmt.Errorf("secret %q not found", args[0])
			}

			fmt.Printf("Secret %q deleted.\n", args[0])
			return nil
		},
	}
}
