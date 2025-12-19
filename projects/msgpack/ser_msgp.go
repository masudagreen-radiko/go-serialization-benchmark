package msgpack

import (
	"github.com/ymz-ncnk/go-serialization-benchmarks/benchser"
	"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

type MsgpSerializer struct{}

func (s MsgpSerializer) Marshal(data common.Data) (bs []byte, err error) {
	return data.MarshalMsg(nil)
}

func (s MsgpSerializer) Unmarshal(bs []byte) (data common.Data, err error) {
	_, err = data.UnmarshalMsg(bs)
	return
}

func (s MsgpSerializer) Name() benchser.ResultName {
	return benchser.NewResultName("msgpack_tinylib")
}

func (s MsgpSerializer) Features() (features []benchser.Feature) {
	return GeneralFeatures
}
