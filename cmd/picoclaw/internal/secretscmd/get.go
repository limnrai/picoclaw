package secretscmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/sipeed/picoclaw/pkg/secrets"
)

func newGetCommand(storeFn func() (*secrets.SecretStore, error)) *cobra.Command {
	return &cobra.Command{
		Use:     "get <key>",
		Short:   "Retrieve a secret value",
		Example: "picoclaw secrets get VIDITREND_TOKEN",
		Args:    cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			store, err := storeFn()
			if err != nil {
				return err
			}

			value, ok := store.Get(args[0])
			if !ok {
				return fmt.Errorf("secret %q not found", args[0])
			}

			fmt.Print(value)
			return nil
		},
	}
}
