package benchser

import (
	"slices"
	"testing"

	"github.com/brianvoe/gofakeit"
	"github.com/ymz-ncnk/go-serialization-benchmarks/data/common"
)

type Data[T any] interface {
	EqualTo(T) error
}

func BenchmarkSerializer[T Data[T]](s Serializer[T], wantFeatures []Feature,
	data []T, b *testing.B) {
	l := len(wantFeatures)
	if l == 0 || (l > 0 && hasFeatures(s, wantFeatures)) {
		b.Run(string(s.Name()), func(b *testing.B) {
			b.ResetTimer()
			doMarshalUnmarshalCheck(s, data, b)
			b.StopTimer()
			b.ReportAllocs()
			ReportBSizeMetric(s, data, b)
		})
	}
}

func ReportBSizeMetric[T any](s Serializer[T], d []T, b *testing.B) {
	var (
		err      error
		bs       []byte
		dataSize int
	)
	dataLen := len(d)
	for i := 0; i < b.N; i++ {
		idx := i % dataLen
		bs, err = s.Marshal(d[idx])
		if err != nil {
			b.Fatal(err)
		}
		dataSize += len(bs)
	}
	b.ReportMetric(float64(dataSize/b.N), "B/size")
}

func CommonData(count int) (data []common.Data, err error) {
	data = make([]common.Data, count)
	for i := range data {
		data[i] = common.Data{
			Str:     gofakeit.UUID(),
			Bool:    gofakeit.Bool(),
			Int32:   gofakeit.Int32(),
			Float64: gofakeit.Float64(),
			Time:    gofakeit.Date(),
		}
	}
	return
}

func doMarshalUnmarshalCheck[T Data[T]](s Serializer[T], d []T,
	b *testing.B) {
	var (
		err  error
		bs   []byte
		data T
	)
	dataLen := len(d)
	for i := 0; i < b.N; i++ {
		idx := i % dataLen
		bs, err = s.Marshal(d[idx])
		if err != nil {
			b.Fatal(err)
		}
		data, err = s.Unmarshal(bs)
		if err != nil {
			b.Fatal(err)
		}
		if err := d[idx].EqualTo(data); err != nil {
			b.Fatal(err)
		}
	}
}

func hasFeatures(s SerializerDesc, features []Feature) bool {
	for i := range features {
		if !slices.Contains(s.Features(), features[i]) {
			return false
		}
	}
	return true
}
