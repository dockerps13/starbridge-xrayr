package mydispatcher

import (
	"io"
	"testing"

	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/buf"
)

type TestCounter int64

func (c *TestCounter) Value() int64 {
	return int64(*c)
}

func (c *TestCounter) Add(v int64) int64 {
	x := int64(*c) + v
	*c = TestCounter(x)
	return x
}

func (c *TestCounter) Set(v int64) int64 {
	*c = TestCounter(v)
	return v
}

func TestStatsWriter(t *testing.T) {
	var c TestCounter
	writer := &SizeStatWriter{
		Counter: &c,
		Writer:  buf.Discard,
	}

	mb := buf.MergeBytes(nil, []byte("abcd"))
	common.Must(writer.WriteMultiBuffer(mb))

	mb = buf.MergeBytes(nil, []byte("efg"))
	common.Must(writer.WriteMultiBuffer(mb))

	if c.Value() != 0 {
		t.Fatal("expected counter to be buffered before flush, got ", c.Value())
	}
	common.Must(writer.Close())
	if c.Value() != 7 {
		t.Fatal("unexpected counter value. want 7, but got ", c.Value())
	}
}

func TestStatsReader(t *testing.T) {
	var c TestCounter
	reader := &SizeStatReader{
		Counter: &c,
		Reader:  buf.NewReader(&singleReadReader{payload: []byte("abcd")}),
	}

	mb, err := reader.ReadMultiBuffer()
	if err != nil {
		t.Fatal(err)
	}
	buf.ReleaseMulti(mb)

	if c.Value() != 0 {
		t.Fatal("expected counter to be buffered before EOF, got ", c.Value())
	}
	_, err = reader.ReadMultiBuffer()
	if err != io.EOF {
		t.Fatal("expected EOF, got ", err)
	}
	if c.Value() != 4 {
		t.Fatal("unexpected counter value. want 4, but got ", c.Value())
	}
}

func TestStatsWriterFlushesAtThreshold(t *testing.T) {
	var c TestCounter
	writer := &SizeStatWriter{
		Counter: &c,
		Writer:  buf.Discard,
	}

	mb := buf.MergeBytes(nil, make([]byte, statFlushThreshold+1))
	common.Must(writer.WriteMultiBuffer(mb))

	if c.Value() != statFlushThreshold+1 {
		t.Fatal("unexpected counter value. want threshold flush, got ", c.Value())
	}
}

type singleReadReader struct {
	payload []byte
	read    bool
}

func (r *singleReadReader) Read(p []byte) (int, error) {
	if r.read {
		return 0, io.EOF
	}
	r.read = true
	return copy(p, r.payload), nil
}
