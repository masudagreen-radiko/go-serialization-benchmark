package msgpack

import (
	"github.com/ymz-ncnk/go-serialization-benchmarks/benchser"
	"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

var GeneralFeatures = []benchser.Feature{
	benchser.Reflect,
	benchser.Binary,
	benchser.Int,
}

var Serializers = []benchser.Serializer[common.Data]{
	Serializer{},
	ShamatonSerializer{},
	UgorjiSerializer{},
	//	NnabeyangSerializer{}, // error
	//	ErukitiSerializer{},   // error
	MsgpSerializer{},
	ShamatonGenSerializer{},
}
