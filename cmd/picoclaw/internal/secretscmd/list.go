package secretscmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/sipeed/picoclaw/pkg/secrets"
)

func newListCommand(storeFn func() (*secrets.SecretStore, error)) *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Short:   "List all secret keys (no values shown)",
		Example: "picoclaw secrets list",
		RunE: func(_ *cobra.Command, _ []string) error {
			store, err := storeFn()
			if err != nil {
				return err
			}

			entries := store.List()
			if len(entries) == 0 {
				fmt.Println("No secrets stored.")
				return nil
			}

			fmt.Println("\nStored Secrets:")
			fmt.Println("---------------")
			for _, e := range entries {
				skill := ""
				if e.Skill != "" {
					skill = fmt.Sprintf(" (skill: %s)", e.Skill)
				}
				fmt.Printf("  %s  [%s]%s\n", e.Key, e.Source, skill)
			}
			return nil
		},
	}
}
