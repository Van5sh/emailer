package cmd

import "github.com/spf13/cobra"

var rootCmd = &cobra.Command{
	Use:   "emailer",
	Short: "CLI email sender using SMTP",
}

func Execute() error {
	return rootCmd.Execute()
}
