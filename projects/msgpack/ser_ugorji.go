package msgpack

import (
	"github.com/ugorji/go/codec"
	"github.com/ymz-ncnk/go-serialization-benchmarks/benchser"
	"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

type UgorjiSerializer struct{}

var ugorjiMsgpackHandle = &codec.MsgpackHandle{}

func (s UgorjiSerializer) Marshal(data common.Data) (bs []byte, err error) {
	enc := codec.NewEncoderBytes(&bs, ugorjiMsgpackHandle)
	err = enc.Encode(data)
	return
}

func (s UgorjiSerializer) Unmarshal(bs []byte) (data common.Data, err error) {
	dec := codec.NewDecoderBytes(bs, ugorjiMsgpackHandle)
	err = dec.Decode(&data)
	return
}

func (s UgorjiSerializer) Name() benchser.ResultName {
	return benchser.NewResultName("msgpack_ugorji")
}

func (s UgorjiSerializer) Features() (features []benchser.Feature) {
	return GeneralFeatures
}
