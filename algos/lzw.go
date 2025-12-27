package algos

type LZW struct {
}

func (a *LZW) Compress(input []byte) ([]byte, error) {
	return input, nil
}

func (a *LZW) Decompress(input []byte) ([]byte, error) {
	return input, nil
}

func (a *LZW) Set(v string) error {
	return nil
}

func (*LZW) String() string {
	return "LZW"
}

func (*LZW) Type() string {
	return "compression algorithm"
}
