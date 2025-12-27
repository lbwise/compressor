package algos

import (
	"github.com/spf13/pflag"
)

type CompressionAlgorithm interface {
	pflag.Value
	Compress(input []byte) ([]byte, error)
	Decompress(input []byte) ([]byte, error)
}

type AlgoConfig struct{}

func NewCompressionAlgo(algo string, config AlgoConfig) CompressionAlgorithm {
	switch algo {
	case "RLE":
		return &RLE{}
	case "LZW":
		return &LZW{}
	default:
		return &GZIP{}
	}

}

//func (ca CompressionAlgorithm) String() string {
//	switch *ca {
//	case RLE:
//		return "RLE"
//	case LZW:
//		return "LZW"
//	default:
//		return "GZIP"
//	}
//}

//func (ca *CompressionAlgorithm) Set(v string) error {
//	switch v {
//	case "gzip":
//		*ca = GZIP
//	case "lzw":
//		*ca = LZW
//	default:
//		*ca = RLE
//	}
//	return nil
//}

//func (ca *CompressionAlgorithm) Type() string {
//	return "compression algorithm"
//}
//
//type AlgoType int
//
//const (
//	RLE AlgoType = iota
//	LZW
//	GZIP
//)
