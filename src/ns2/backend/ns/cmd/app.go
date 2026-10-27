/*
Copyright © 2026 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"github.com/jowens25/ns/ns/lib"
	"github.com/spf13/cobra"
)

// statusCmd represents the status command
var appCmd = &cobra.Command{
	Use:   "app",
	Short: "configuration app",
	Long:  `this is a cross platform configuration app`,
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		lib.StartConfigApp()
	},
}

func init() {
	rootCmd.AddCommand(appCmd)

}
