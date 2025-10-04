/*
Copyright © 2025 Emmanuel Doji <emmanuel.doji@example.com>
*/
package cmd

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"snow-cli/pkg/currency"
	"snow-cli/pkg/exchange"
)

// convertCmd represents the convert command
var convertCmd = &cobra.Command{
	Use:   "convert [amount] [from] [to]",
	Short: "Convert currency amount",
	Long:  `Convert currency amount from one currency to another with real-time exchange rates.`,
	Args:  cobra.ExactArgs(3),
	Run: func(cmd *cobra.Command, args []string) {
		amount, err := strconv.ParseFloat(args[0], 64)
		if err != nil {
			fmt.Printf("Invalid amount: %s\n", args[0])
			return
		}

		from := strings.ToUpper(args[1])
		to := strings.ToUpper(args[2])

		// Validate currencies
		if !currency.IsFiat(from) && !currency.IsCrypto(from) {
			fmt.Printf("Unsupported currency: %s\n", from)
			return
		}
		if !currency.IsFiat(to) && !currency.IsCrypto(to) {
			fmt.Printf("Unsupported currency: %s\n", to)
			return
		}

		fmt.Printf("Converting %s to %s...\n\n", currency.FormatCurrency(amount, from), to)

		// Perform conversion using exchange package
		result, err := exchange.Convert(amount, from, to)
		if err != nil {
			fmt.Printf("Conversion failed: %v\n", err)
			return
		}

		// Display results
		fmt.Println("Conversion Result:")
		fmt.Println("==========================================")
		fmt.Printf("From: %s\n", currency.FormatCurrency(result.Amount, result.From))
		fmt.Printf("To: %s\n", currency.FormatCurrency(result.ConvertedAmount, result.To))
		fmt.Printf("Rate: 1 %s = %s\n", result.From, currency.FormatCurrency(result.Rate, result.To))
		fmt.Printf("Time: %s\n", result.Timestamp.Format("2006-01-02 15:04:05"))
		fmt.Println("==========================================")
	},
}

func init() {
	rootCmd.AddCommand(convertCmd)
}