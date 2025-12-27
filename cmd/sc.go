/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/lbwise/learning/compressor/algos"
	"github.com/spf13/cobra"
)

var (
	inline bool
	algo   algos.CompressionAlgorithm
)

// scCmd represents the sc command
var scCmd = &cobra.Command{
	Use:   "sc",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("sc called", inline)
		fmt.Println("algo called", algo.String())

		//if inline {
		//	input := args[0]
		//
		//	out, err := algos.Compress(input)
		//	if err != nil {
		//		return err
		//	}
		//	err = SaveCompression("test", out, algo)
		//	if err != nil {
		//		return err
		//	}
		//}
		//
		return nil
	},
}

func SaveCompression(name, content string, algo algos.CompressionAlgorithm) error {
	err := os.WriteFile(fmt.Sprintf("./out/%s.%s", name, strings.ToLower(algo.String())), []byte(content), 0666)
	if err != nil {
		return err
	}

	return nil
}

func init() {
	scCmd.Flags().BoolVarP(&inline, "inline", "i", false, "Inline input")

	scCmd.Flags().Var(
		algo,
		"algo",
		"compression algorithm: rle|lzw|gzip",
	)

	rootCmd.AddCommand(scCmd)
}
