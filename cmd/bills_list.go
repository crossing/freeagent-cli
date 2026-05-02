package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

// listCmd represents the list command
var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List all bills",
	RunE: func(cmd *cobra.Command, args []string) error {
		bills, err := apiClient.ListBills()
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(bills)
	},
}

func init() {
	billsCmd.AddCommand(listCmd)
}
