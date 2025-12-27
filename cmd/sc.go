/*
Copyright © 2025 NAME HERE <EMAIL ADDRESS>
*/
package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"testing"

	"github.com/lbwise/learning/compressor/algos"
	"github.com/spf13/cobra"
)

var (
	inlineInput  bool
	inlineOutput bool
	algoType     algos.AlgoType
)

/*
we want:
open a file and create a new file
for eof:
	read a chunk -> compress chunk -> write chunk
close files
*/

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
		algo := algos.NewCompressionAlgo(algoType, algos.NewAlgoConfig())

		var r io.Reader
		if inlineInput {
			r = strings.NewReader(args[0])
		} else {
			f, err := os.OpenFile(fmt.Sprintf("./out/%s.txt", args[0]), os.O_RDONLY, 0666)
			if err != nil {
				return err
			}
			defer f.Close()
			r = bufio.NewReader(f)
		}

		var w io.Writer
		if inlineOutput {
			w = os.Stdout
		} else {
			f, err := os.Create(fmt.Sprintf("./out/%s.%s", args[0], strings.ToLower(algoType.String())))
			if err != nil {
				return err
			}
			defer f.Close()
			w = bufio.NewWriter(f)
		}

		var inSize int
		var outSize int
		buf := make([]byte, 1024)
		for {
			n, err := r.Read(buf)
			inSize += n
			if err != nil {
				if err == io.EOF {
					compRatio := float32(outSize) / float32(inSize) * 100.
					fmt.Printf("OUT: %d bytes\n", outSize)
					fmt.Printf("COMP RATIO: %.2f%%\n", compRatio)
					fmt.Printf("SAVED TO: %s.%s\n", args[0], strings.ToLower(algoType.String()))
					return nil
				}
			}

			out, err := algo.Compress(buf)
			outSize += len(out)
			if err != nil {
				return err
			}
			_, err = w.Write(out)
			if err != nil {
				return err
			}
		}
	},
}

func SaveCompression(name, content string, algo algos.CompressionAlgorithm) error {
	err := os.WriteFile(fmt.Sprintf("./out/%s.%s", name, strings.ToLower(algoType.String())), []byte(content), 0666)
	if err != nil {
		return err
	}

	return nil
}

func ReadFile(name string) ([]byte, error) {
	f, err := os.OpenFile(name, os.O_RDONLY, 0666)
	if err != nil {
		return nil, err
	}
	var out []byte
	defer f.Close()
	r := bufio.NewReader(f)
	buf := make([]byte, 1024)
	for {
		_, err := r.Read(buf)
		if err != nil {
			if err == io.EOF {
				return out, nil
			} else {
				return nil, err
			}
		}
		out = append(out, buf...)
	}
}

func TestReadFile(t *testing.T) {
	out, err := ReadFile("../out/test.sc")
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println(string(out))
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
