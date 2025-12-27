package algos

type GZIP struct {
}

func (a *GZIP) Compress(input []byte) ([]byte, error) {
	return input, nil
}

func (a *GZIP) Decompress(input []byte) ([]byte, error) {
	return input, nil
}

func (a *GZIP) Set(v string) error {
	return nil

}

func (*GZIP) String() string {
	return "GZIP"
}

func (*GZIP) Type() string {
	return "compression algorithm"
}
