package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	"github.com/lbwise/learning/compressor/algos"
)

func setReader(args []string) (io.Reader, func() error, error) {
	var r io.Reader
	closer := func() error { return nil }
	if inlineInput {
		r = strings.NewReader(args[0])
	} else {
		f, err := os.OpenFile(fmt.Sprintf("./out/%s.txt", args[0]), os.O_RDONLY, 0666)
		if err != nil {
			return nil, nil, err
		}

		closer = f.Close
		r = bufio.NewReader(f)
	}
	return r, closer, nil
}

func setWriter(args []string) (io.Writer, string, func() error, error) {
	var fileName string
	var w io.Writer
	closer := func() error { return nil }
	if inlineOutput {
		w = os.Stdout
	} else {
		if inlineOutput {
			datetime := strings.Join(strings.Split(time.Now().String()[:19], " "), "-")
			fileName = fmt.Sprintf("inline-comp-%s", datetime)
		} else {
			fileName = args[0]
		}

		f, err := os.Create(fmt.Sprintf("./out/%s.%s", fileName, strings.ToLower(algoType.String())))
		if err != nil {
			return nil, "", nil, err
		}
		w = bufio.NewWriter(f)
		closer = f.Close
	}
	return w, fileName, closer, nil
}

func readAndCompress(algo algos.CompressionAlgorithm, r io.Reader, w io.Writer) (int, int, error) {
	var inSize int
	var outSize int
	buf := make([]byte, 1024)
	for {
		n, err := r.Read(buf)
		inSize += n
		if err != nil {
			if err == io.EOF {
				return inSize, outSize, nil
			}
		}

		out, err := algo.Compress(buf)
		outSize += len(out)
		if err != nil {
			return 0, 0, err
		}
		_, err = w.Write(out)
		if err != nil {
			return 0, 0, err
		}
	}
}
