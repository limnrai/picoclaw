package secretscmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/sipeed/picoclaw/pkg/secrets"
)

func newSetCommand(storeFn func() (*secrets.SecretStore, error)) *cobra.Command {
	var skill string

	cmd := &cobra.Command{
		Use:     "set <key> <value>",
		Short:   "Store a secret value",
		Example: "picoclaw secrets set VIDITREND_TOKEN mytoken123 --skill viditrend",
		Args:    cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			store, err := storeFn()
			if err != nil {
				return err
			}

			if err := store.Set(args[0], args[1], secrets.SourceHuman, skill); err != nil {
				return fmt.Errorf("failed to store secret: %w", err)
			}

			fmt.Printf("Secret %q stored.\n", args[0])
			return nil
		},
	}

	cmd.Flags().StringVar(&skill, "skill", "", "skill name this secret belongs to")
	return cmd
}
