package msgpack

import (
	"time"

	gomsgpack "github.com/nnabeyang/go-msgpack"
	"github.com/ymz-ncnk/go-serialization-benchmarks/benchser"
	"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

type NnabeyangSerializer struct{}

type NnabeyangData struct {
	Str     string
	Bool    bool
	Int32   int64
	Float64 float64
	Time    int64
}

func (s NnabeyangSerializer) Marshal(data common.Data) (bs []byte, err error) {
	nd := NnabeyangData{
		Str:     data.Str,
		Bool:    data.Bool,
		Int32:   int64(data.Int32),
		Float64: data.Float64,
		Time:    data.Time.UnixNano(),
	}
	return gomsgpack.Marshal(nd, false)
}

func (s NnabeyangSerializer) Unmarshal(bs []byte) (data common.Data, err error) {
	var nd NnabeyangData
	err = gomsgpack.Unmarshal(bs, &nd)
	if err != nil {
		return
	}
	data.Str = nd.Str
	data.Bool = nd.Bool
	data.Int32 = int32(nd.Int32)
	data.Float64 = nd.Float64
	data.Time = time.Unix(0, nd.Time)
	return
}

func (s NnabeyangSerializer) Name() benchser.ResultName {
	return benchser.NewResultName("msgpack_nnabeyang")
}

func (s NnabeyangSerializer) Features() (features []benchser.Feature) {
	return GeneralFeatures
}
