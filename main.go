package main

import (
    "github.com/spf13/cobra"
    "os"
)

func main() {
    rootCmd := &cobra.Command{Use: "oc"}
    rootCmd.AddCommand(slaCmd)
    if err := rootCmd.Execute(); err != nil {
        os.Exit(1)
    }
}

var slaCmd = &cobra.Command{
    Use:   "sla",
    Short: "SLA command",
}

var worldCmd = &cobra.Command{
    Use:   "world",
    Short: "Prints Hello World",
    Run: func(cmd *cobra.Command, args []string) {
        println("Hello World")
    },
}

func init() {
    slaCmd.AddCommand(worldCmd)
}