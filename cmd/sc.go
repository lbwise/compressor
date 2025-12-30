package cmd

import (
	"fmt"
	"strings"

	"github.com/lbwise/learning/compressor/algos"
	"github.com/spf13/cobra"
)

var (
	inlineInput  bool
	inlineOutput bool
	algoType     algos.AlgoType
)

// scCmd represents the sc command
var scCmd = &cobra.Command{
	Use:   "sc",
	Short: "CLI text compressor",
	Long: `A cli for compressing text with 3 different compression algorithm options.
Inline or file compression is available`,
	RunE: func(cmd *cobra.Command, args []string) error {
		algo := algos.NewCompressionAlgo(algoType, algos.NewAlgoConfig())

		r, rCloser, err := setReader(args)
		if err != nil {
			return err
		}

		w, fileName, wCloser, err := setWriter(args)
		if err != nil {
			return err
		}

		defer rCloser()
		defer wCloser()

		inSize, outSize, err := readAndCompress(algo, r, w)
		if err != nil {
			return err
		}

		compRatio := float64(inSize) / float64(outSize) * 100
		fmt.Printf("\nOUT: %d bytes\n", outSize)
		fmt.Printf("COMP RATIO: %.2f%%\n", compRatio)
		if !inlineOutput {
			fmt.Printf("SAVED TO: %s.%s\n", fileName, strings.ToLower(algoType.String()))
		}
		return nil
	},
}

func init() {
	scCmd.Flags().BoolVarP(&inlineInput, "inlineInput", "i", false, "Inline input")
	scCmd.Flags().BoolVarP(&inlineOutput, "inlineOutput", "o", false, "Inline output")

	scCmd.Flags().Var(
		&algoType,
		"algo",
		"compression algorithm: rle|lzw|gzip",
	)

	rootCmd.AddCommand(scCmd)
}
