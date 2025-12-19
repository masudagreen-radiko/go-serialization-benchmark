package msgpack

import (
	"github.com/shamaton/msgpackgen/msgpack"
	"github.com/ymz-ncnk/go-serialization-benchmarks/benchser"
	"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

func init() {
	common.RegisterGeneratedResolver()
}

type ShamatonGenSerializer struct{}

func (s ShamatonGenSerializer) Marshal(data common.Data) (bs []byte, err error) {
	return msgpack.Marshal(data)
}

func (s ShamatonGenSerializer) Unmarshal(bs []byte) (data common.Data, err error) {
	err = msgpack.Unmarshal(bs, &data)
	return
}

func (s ShamatonGenSerializer) Name() benchser.ResultName {
	return benchser.NewResultName("msgpack_shamaton_gen")
}

func (s ShamatonGenSerializer) Features() (features []benchser.Feature) {
	return GeneralFeatures
}
