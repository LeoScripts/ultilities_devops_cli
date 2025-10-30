package cmd

import (
	"log"
	"ultilities_devops_cli/utils"

	"github.com/spf13/cobra"
)

// base64Cmd represents the base64 command
var base64Cmd = &cobra.Command{
	Use:   "base64",
	Short: "Encode and decode of strings",
	Long: `Encode and decode of strings to base64

	Example:
		encode: ./yourApp base64 --e "myword"
		encode: ./yourApp base64 --d "myword"
		`,
	Run: func(cmd *cobra.Command, args []string) {
		encodeStr, err := cmd.Flags().GetString("e")
		if err != nil {
			log.Println(err)
		}
		if encodeStr != "" {
			encode := utils.EncodeString(encodeStr)
			cmd.Println(encode)
		}

		decodeStr, err := cmd.Flags().GetString("d")
		if err != nil {
			log.Println(err)
		}
		if decodeStr != "" {
			decode := utils.DecodingString(decodeStr)
			cmd.Println(decode)
		}
	},
}

func init() {
	rootCmd.AddCommand(base64Cmd)

	// add flags
	base64Cmd.PersistentFlags().String("e", "", "Encoding to string")
	base64Cmd.PersistentFlags().String("d", "", "ecoding to string")
}
