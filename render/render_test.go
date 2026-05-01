package render

import "testing"

func TestGetBuffer_ReturnsSameSlice(t *testing.T) {
	buf := make([]byte, 1024)
	r := Render{Buffer: buf}
	got := r.GetBuffer()
	if &got[0] != &buf[0] {
		t.Error("GetBuffer should return the same underlying slice")
	}
}

func TestGetBufferLength_InitialValue(t *testing.T) {
	r := Render{}
	// Bufferpos==0 => 0/50 + 5 = 5
	got := r.GetBufferLength()
	if got != 5 {
		t.Errorf("expected GetBufferLength()=5 when Bufferpos=0, got %d", got)
	}
}

func TestGetBufferLength_WithBufferpos(t *testing.T) {
	r := Render{Bufferpos: 500}
	// 500/50 + 5 = 10 + 5 = 15
	got := r.GetBufferLength()
	if got != 15 {
		t.Errorf("expected GetBufferLength()=15 when Bufferpos=500, got %d", got)
	}
}

// trans computes hibyte(a*b) << 1, i.e. ((a * b) >> 8) << 1.
func TestTrans_Zero(t *testing.T) {
	if got := trans(0, 255); got != 0 {
		t.Errorf("trans(0, 255): expected 0, got %d", got)
	}
}

func TestTrans_KnownValue(t *testing.T) {
	// trans(128, 128): (128*128)>>8 = 16384>>8 = 64; 64<<1 = 128
	got := trans(128, 128)
	if got != 128 {
		t.Errorf("trans(128, 128): expected 128, got %d", got)
	}
}

func TestTrans_Symmetry(t *testing.T) {
	// trans should be symmetric: trans(a,b) == trans(b,a)
	a, b := byte(100), byte(200)
	if trans(a, b) != trans(b, a) {
		t.Errorf("trans is not symmetric: trans(%d,%d)=%d, trans(%d,%d)=%d",
			a, b, trans(a, b), b, a, trans(b, a))
	}
}
