/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"log"
	"ultilities_devops_cli/utils"

	"github.com/spf13/cobra"
)

// epochCmd represents the epoch command
var epochCmd = &cobra.Command{
	Use:   "epoch",
	Short: "Epoch - timer unixd",
	Long: `Epoch - timer unix
	convert number with count made since 1970

		create epoch ex:
			go run main.go epoch --n "31-10-2025 08:00:00"
		converte epoch to human ex:
			go run main.go epoch --c 1761897600

`,
	Run: func(cmd *cobra.Command, args []string) {
		epoch := cmd.Flag("c").Value.String()
		if epoch != "" {
			epochConverter := utils.ConvertEpochToHuman(epoch)
			cmd.Println(epochConverter)
		}

		newEpoch := cmd.Flag("n").Value.String()
		if newEpoch != "" {
			epochCreate := utils.NewEpoch(newEpoch)
			cmd.Println(epochCreate)
		}

		if epoch == "" && newEpoch == "" {
			log.Fatal("insert flag(c or n) end value")
		}
	},
}

func init() {
	rootCmd.AddCommand(epochCmd)
	epochCmd.PersistentFlags().String("c", "", "epoch convert to data value time")
	epochCmd.PersistentFlags().String("n", "", "new epoch data value")
}
