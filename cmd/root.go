package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
    Use:   "sla",
    Short: "SLA command for OpenShift client",
}

var worldCmd = &cobra.Command{
    Use:   "world",
    Short: "Prints 'Hello World'",
    Run: func(cmd *cobra.Command, args []string) {
        fmt.Println("Hello World")
    },
}

func init() {
    rootCmd.AddCommand(worldCmd)
}

func GetRootCmd() *cobra.Command {
    return rootCmd
}