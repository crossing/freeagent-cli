package cmd

import (
	"encoding/json"
	"os"

	"github.com/spf13/cobra"
)

var bankAccount string

// transactionsListCmd represents the list command
var transactionsListCmd = &cobra.Command{
	Use:   "list",
	Short: "List bank transactions",
	RunE: func(cmd *cobra.Command, args []string) error {
		transactions, err := apiClient.ListBankTransactions(bankAccount)
		if err != nil {
			return err
		}

		return json.NewEncoder(os.Stdout).Encode(transactions)
	},
}

func init() {
	transactionsCmd.AddCommand(transactionsListCmd)
	transactionsListCmd.Flags().StringVar(&bankAccount, "bank-account", "", "Bank account URI")
}
