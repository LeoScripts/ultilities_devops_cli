/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"log"
	"ultilities_devops_cli/utils"

	"github.com/spf13/cobra"
)

// printscreenCmd represents the printscreen command
var printscreenCmd = &cobra.Command{
	Use:   "printscreen",
	Short: "A printscreen in background",
	Long: `A printscreen to display in background

		run:
			go run main.go printscreen --
	`,
	Run: func(cmd *cobra.Command, args []string) {
		site, err := cmd.Flags().GetString("site")
		cmd.Println(site)
		if err != nil {
			log.Fatal(err)
		}
		if site != "" {
			utils.GetChromeScreenShot(site, 100)
		}
		if site == "" {
			log.Println("required flag (--site) end your URL")
		}
	},
}

func init() {
	rootCmd.AddCommand(printscreenCmd)

	printscreenCmd.PersistentFlags().String("site", "", "execute screenshot to url")
}
