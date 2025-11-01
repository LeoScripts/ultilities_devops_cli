package cmd

import (
	"log"
	"ultilities_devops_cli/utils"

	"github.com/spf13/cobra"
)

// whoisCmd represents the whois command
var whoisCmd = &cobra.Command{
	Use:   "whois",
	Short: "search WHOIS",
	Long: `WHOIS is a protocol used on the internet
	to query detailed information about domain name ownership.

		run: go run main.go whois --host www.YOUR_DOMAIN.com.br


	`,
	Run: func(cmd *cobra.Command, args []string) {
		host, err := cmd.Flags().GetString("host")
		if err != nil {
			log.Fatal(err)
		}

		if host != "" {
			result := utils.GetWhois(host)
			cmd.Printf(" Server: %s\n Owner: %s\n Emain ADM: %s\n Expiration: %s\n",
				result.NameServer,
				result.Owner,
				result.AdminEmail,
				result.ExpirationDate,
			)
		}

		if host == "" {
			log.Fatal("host is required")
		}
	},
}

func init() {
	rootCmd.AddCommand(whoisCmd)
	whoisCmd.PersistentFlags().String("host", "", "host search")
}
