package algos

import (
	"bytes"
	"compress/gzip"
)

type GZIP struct {
}

func (a *GZIP) Compress(input []byte) ([]byte, error) {
	buf := new(bytes.Buffer)
	zw := gzip.NewWriter(buf)
	defer zw.Close()
	_, err := zw.Write(input)
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func (a *GZIP) Decompress(input []byte) ([]byte, error) {
	out := make([]byte, len(input))
	zr, err := gzip.NewReader(bytes.NewReader(input))
	if err != nil {
		return nil, err
	}
	defer zr.Close()

	_, err = zr.Read(out)
	if err != nil {
		return nil, err
	}
	return input, nil
}
