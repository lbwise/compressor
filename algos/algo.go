package algos

import "fmt"

type CompressionAlgorithm interface {
	Compress(input []byte) ([]byte, error)
	Decompress(input []byte) ([]byte, error)
}

type AlgoConfig struct{}

func NewAlgoConfig() *AlgoConfig {
	return &AlgoConfig{}
}

func NewCompressionAlgo(algo AlgoType, config *AlgoConfig) CompressionAlgorithm {
	switch algo {
	case RLEType:
		return &RLE{}
	case LZWType:
		return &LZW{}
	default:
		return &GZIP{}
	}
}

func (at *AlgoType) String() string {
	switch *at {
	case RLEType:
		return "RLE"
	case LZWType:
		return "LZW"
	default:
		return "GZIP"
	}
}

type AlgoType int

func (at *AlgoType) Set(v string) error {
	switch v {
	case "gzip":
		*at = GZIPType
	case "lzw":
		*at = LZWType
	case "rle":
		*at = RLEType
	default:
		return fmt.Errorf("unknown algo type - %s", v)
	}
	return nil
}

func (at *AlgoType) Type() string {
	return "compression algorithm"
}

const (
	RLEType AlgoType = iota
	LZWType
	GZIPType
)
