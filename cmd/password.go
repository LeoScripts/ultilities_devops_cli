/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"log"
	"ultilities_devops_cli/utils"

	"github.com/spf13/cobra"
)

// passwordCmd represents the password command
var passwordCmd = &cobra.Command{
	Use:   "password",
	Short: "A password generate",
	Long: `Generate base64 password
		ex:
			go run main.go  password

		with tag ex:
			go run main.go  password --s 10

	`,
	Run: func(cmd *cobra.Command, args []string) {
		sizePassword, err := cmd.Flags().GetInt("s")
		if err != nil {
			log.Fatal(err)
		}

		cmd.Println(utils.GeneratePassword(sizePassword))
	},
}

func init() {
	rootCmd.AddCommand(passwordCmd)

	passwordCmd.PersistentFlags().Int("s", 16, "size base64 password generate")

}
