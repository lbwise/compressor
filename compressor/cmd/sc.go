/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var scCommand = &cobra.Command{
	Use:   "sc",
	Short: "sc compresses text into .sc files",
	Long:  `sc uses various text compression algorithms and converts them into .sc files. Algorithms include: run length encoding, lvez and gzip`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) < 1 {
			panic("need at least 1 argument")
		}

		if args[0] == "compress" {
			stdReader := cmd.InOrStdin()
			scanner := bufio.NewScanner(stdReader)
			for scanner.Scan() {
				line := scanner.Text()
				fmt.Println("Processed:", line)
			}
		}
	},
}

func init() {
	//cobra.OnInitialize(initConfig)
	//scCommand.AddCommand(scCmd)
}

func Execute() {
	if err := scCommand.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	//rootCmd.AddCommand(scCmd)

	// Here you will define your flags and configuration settings.

	// Cobra supports Persistent Flags which will work for this command
	// and all subcommands, e.g.:
	// scCmd.PersistentFlags().String("foo", "", "A help for foo")

	// Cobra supports local flags which will only run when this command
	// is called directly, e.g.:
	// scCmd.Flags().BoolP("toggle", "t", false, "Help message for toggle")
}
