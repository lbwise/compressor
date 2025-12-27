package algos

type GZIP struct {
}

func (a *GZIP) Compress(input []byte) ([]byte, error) {
	return input, nil
}

func (a *GZIP) Decompress(input []byte) ([]byte, error) {
	return input, nil
}
