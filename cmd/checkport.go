/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"log"
	"ultilities_devops_cli/utils"

	"github.com/spf13/cobra"
)

// checkportCmd represents the checkport command
var checkportCmd = &cobra.Command{
	Use:   "checkport",
	Short: "Check your host ports",
	Long: `Check your host ports opened or closed "similar to NMAP"
		ex:
			./yourApp checkport --h www.google.com --p 80,443,22,56,21

		obs:
			80 => HTTP
			443 => HTTPS
			22 => SSH
			56 => XNS (Xerox Network Systems)
			21 => FTP
	`,
	Run: func(cmd *cobra.Command, args []string) {
		host, err := cmd.Flags().GetString("h")
		if err != nil {
			log.Fatal("Error parameter host: ", err)
		}
		if host == "" {
			cmd.Println("must insert host!!!: ")
		}

		ports, err := cmd.Flags().GetString("p")
		if err != nil {
			log.Fatal("Error parameter ports: ", err)
		}

		if ports == "" {
			cmd.Println("must insert ports!!!: ")
		}

		utils.CheckPort(host, ports)
	},
}

func init() {
	rootCmd.AddCommand(checkportCmd)

	checkportCmd.PersistentFlags().String("h", "", "validate host")
	checkportCmd.PersistentFlags().String("p", "", "port list")
}
