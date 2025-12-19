package msgpack

import (
	"bytes"
	"time"

	erukiti "github.com/erukiti/go-msgpack"
	"github.com/ymz-ncnk/go-serialization-benchmarks/benchser"
	"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

type ErukitiSerializer struct{}

type ErukitiData struct {
	Str     string
	Bool    bool
	Int32   int64
	Float64 float64
	Time    int64
}

func (s ErukitiSerializer) Marshal(data common.Data) (bs []byte, err error) {
	ed := ErukitiData{
		Str:     data.Str,
		Bool:    data.Bool,
		Int32:   int64(data.Int32),
		Float64: data.Float64,
		Time:    data.Time.UnixNano(),
	}
	buf := &bytes.Buffer{}
	enc := erukiti.NewEncoder(buf)
	err = enc.Encode(ed)
	return buf.Bytes(), err
}

func (s ErukitiSerializer) Unmarshal(bs []byte) (data common.Data, err error) {
	buf := bytes.NewReader(bs)
	dec := erukiti.NewDecoder(buf)
	var ed ErukitiData
	_, _, err = dec.Decode(&ed)
	if err != nil {
		return
	}
	data.Str = ed.Str
	data.Bool = ed.Bool
	data.Int32 = int32(ed.Int32)
	data.Float64 = ed.Float64
	data.Time = time.Unix(0, ed.Time)
	return
}

func (s ErukitiSerializer) Name() benchser.ResultName {
	return benchser.NewResultName("msgpack_erukiti")
}

func (s ErukitiSerializer) Features() (features []benchser.Feature) {
	return GeneralFeatures
}
