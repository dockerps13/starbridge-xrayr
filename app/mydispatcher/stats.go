package mydispatcher

import (
	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/buf"
	"github.com/xtls/xray-core/features/stats"
)

const statFlushThreshold = 1024 * 1024

type SizeStatWriter struct {
	Counter stats.Counter
	Writer  buf.Writer
	pending int64
}

type SizeStatReader struct {
	Counter stats.Counter
	Reader  buf.Reader
	pending int64
}

func (r *SizeStatReader) add(size int64) {
	r.pending += size
	if r.pending >= statFlushThreshold {
		r.flush()
	}
}

func (r *SizeStatReader) flush() {
	if r.pending == 0 {
		return
	}
	r.Counter.Add(r.pending)
	r.pending = 0
}

func (w *SizeStatWriter) add(size int64) {
	w.pending += size
	if w.pending >= statFlushThreshold {
		w.flush()
	}
}

func (w *SizeStatWriter) flush() {
	if w.pending == 0 {
		return
	}
	w.Counter.Add(w.pending)
	w.pending = 0
}

func (r *SizeStatReader) ReadMultiBuffer() (buf.MultiBuffer, error) {
	mb, err := r.Reader.ReadMultiBuffer()
	if mb != nil {
		r.add(int64(mb.Len()))
	}
	if err != nil {
		r.flush()
	}
	return mb, err
}

func (w *SizeStatWriter) WriteMultiBuffer(mb buf.MultiBuffer) error {
	w.add(int64(mb.Len()))
	return w.Writer.WriteMultiBuffer(mb)
}

func (w *SizeStatWriter) Close() error {
	w.flush()
	return common.Close(w.Writer)
}

func (w *SizeStatWriter) Interrupt() {
	w.flush()
	common.Interrupt(w.Writer)
}

func (r *SizeStatReader) Close() error {
	r.flush()
	return common.Close(r.Reader)
}

func (r *SizeStatReader) Interrupt() {
	r.flush()
	common.Interrupt(r.Reader)
}
