package msgpack

import (
"github.com/shamaton/msgpack/v2"
"github.com/ymz-ncnk/go-serialization-benchmarks/benchser"
"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

type ShamatonSerializer struct{}

func (s ShamatonSerializer) Marshal(data common.Data) (bs []byte, err error) {
	return msgpack.Marshal(data)
}

func (s ShamatonSerializer) Unmarshal(bs []byte) (data common.Data, err error) {
	err = msgpack.Unmarshal(bs, &data)
	return
}

func (s ShamatonSerializer) Name() benchser.ResultName {
	return benchser.NewResultName("msgpack_shamaton")
}

func (s ShamatonSerializer) Features() (features []benchser.Feature) {
	return GeneralFeatures
}
