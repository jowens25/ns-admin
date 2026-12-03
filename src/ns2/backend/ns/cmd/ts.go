/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/spf13/cobra"
)

// statusCmd represents the status command
var tsCmd = &cobra.Command{
	Use:   "ts",
	Short: "test time server readers",
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		return nil
		//return lib.RunSerialServer()

	},
}

var tempCmp = &cobra.Command{
	Use:   "temp",
	Short: "temp test of go stuff",
	Run: func(cmd *cobra.Command, args []string) {

	},
}

func init() {
	rootCmd.AddCommand(tsCmd)

}
