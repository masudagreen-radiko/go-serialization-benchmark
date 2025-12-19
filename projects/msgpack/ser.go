package msgpack

import (
"github.com/vmihailenco/msgpack/v5"
"github.com/ymz-ncnk/go-serialization-benchmarks/benchser"
"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

type Serializer struct{}

func (s Serializer) Marshal(data common.Data) (bs []byte, err error) {
	return msgpack.Marshal(data)
}

func (s Serializer) Unmarshal(bs []byte) (data common.Data, err error) {
	err = msgpack.Unmarshal(bs, &data)
	return
}

func (s Serializer) Name() benchser.ResultName {
	return benchser.NewResultName("msgpack")
}

func (s Serializer) Features() (features []benchser.Feature) {
	return GeneralFeatures
}
