package sammain

import (
	"testing"

	"github.com/deadprogram/sam/config"
	"github.com/deadprogram/sam/render"
)

func defaultSam() *Sam {
	return &Sam{Config: config.DefaultConfig()}
}

func setInput(s *Sam, phonetic string) {
	var buf [256]byte
	copy(buf[:], []byte(phonetic))
	s.SetInput(buf)
}

// ---- Parser1 ---------------------------------------------------------------

func TestParser1_SingleVowel(t *testing.T) {
	// "IY" is phoneme index 5; \x9B is the end-of-input marker.
	s := defaultSam()
	s.Init()
	setInput(s, "IY\x9B")

	if !s.Parser1() {
		t.Fatal("Parser1 returned false for valid phonetic input 'IY'")
	}
	if s.phonemeindex[0] != 5 {
		t.Errorf("expected phonemeindex[0]=5 (IY), got %d", s.phonemeindex[0])
	}
	if s.phonemeindex[1] != render.PhonemeEnd {
		t.Errorf("expected phonemeindex[1]=%d (PhonemeEnd), got %d",
			render.PhonemeEnd, s.phonemeindex[1])
	}
}

func TestParser1_TwoPhonemes(t *testing.T) {
	// "IY" = 5, "AA" = 9
	s := defaultSam()
	s.Init()
	setInput(s, "IYAA\x9B")

	if !s.Parser1() {
		t.Fatal("Parser1 returned false for 'IYAA'")
	}
	if s.phonemeindex[0] != 5 {
		t.Errorf("phonemeindex[0]: want 5, got %d", s.phonemeindex[0])
	}
	if s.phonemeindex[1] != 9 {
		t.Errorf("phonemeindex[1]: want 9, got %d", s.phonemeindex[1])
	}
	if s.phonemeindex[2] != render.PhonemeEnd {
		t.Errorf("phonemeindex[2]: want PhonemeEnd, got %d", s.phonemeindex[2])
	}
}

func TestParser1_StressMarker(t *testing.T) {
	// "IY5" — stress marker '5' is at index 5 in StressInputTable.
	s := defaultSam()
	s.Init()
	setInput(s, "IY5\x9B")

	if !s.Parser1() {
		t.Fatal("Parser1 returned false for 'IY5'")
	}
	if s.phonemeindex[0] != 5 {
		t.Errorf("phonemeindex[0]: want 5, got %d", s.phonemeindex[0])
	}
	if s.stress[0] != 5 {
		t.Errorf("stress[0]: want 5, got %d", s.stress[0])
	}
}

func TestParser1_EmptyInput(t *testing.T) {
	// Just the end marker — produces a zero-phoneme sequence.
	s := defaultSam()
	s.Init()
	setInput(s, "\x9B")

	if !s.Parser1() {
		t.Fatal("Parser1 returned false for empty phonetic input")
	}
	if s.phonemeindex[0] != render.PhonemeEnd {
		t.Errorf("expected phonemeindex[0]=PhonemeEnd for empty input, got %d",
			s.phonemeindex[0])
	}
}

func TestParser1_InvalidChar_ReturnsFalse(t *testing.T) {
	// 'H' is not in SignInputTable1 and not a stress marker → Parser1 must
	// return false.
	s := defaultSam()
	s.Init()
	setInput(s, "H\x9B")

	if s.Parser1() {
		t.Error("Parser1 should return false for unrecognised phoneme 'H'")
	}
}

// ---- Insert ----------------------------------------------------------------

func TestInsert_ShiftsPhonemes(t *testing.T) {
	s := defaultSam()
	// Manually place two phonemes followed by end marker.
	s.phonemeindex[0] = 5   // IY
	s.phonemeindex[1] = 9   // AA
	s.phonemeindex[2] = 255 // end

	s.Insert(1, 7, 3, 2) // insert phoneme 7 at position 1

	if s.phonemeindex[0] != 5 {
		t.Errorf("phonemeindex[0]: want 5, got %d", s.phonemeindex[0])
	}
	if s.phonemeindex[1] != 7 {
		t.Errorf("phonemeindex[1]: want 7, got %d", s.phonemeindex[1])
	}
	if s.phonemeindex[2] != 9 {
		t.Errorf("phonemeindex[2]: want 9, got %d", s.phonemeindex[2])
	}
	if s.phonemeLength[1] != 3 {
		t.Errorf("phonemeLength[1]: want 3, got %d", s.phonemeLength[1])
	}
	if s.stress[1] != 2 {
		t.Errorf("stress[1]: want 2, got %d", s.stress[1])
	}
}

// ---- SAMMain (integration) -------------------------------------------------

func TestSAMMain_SimplePhonetics(t *testing.T) {
	// A basic phonetic string that the full pipeline should process without
	// error.  We only check the return value here; audio output is not tested.
	s := defaultSam()
	setInput(s, "IY\x9B")

	if !s.SAMMain() {
		t.Fatal("SAMMain returned false for valid phonetic input 'IY'")
	}
}

func TestSAMMain_Deterministic(t *testing.T) {
	// Running SAMMain twice on the same input must produce identical phoneme
	// and length arrays.
	run := func() ([256]byte, [256]byte) {
		s := defaultSam()
		setInput(s, "IYAA\x9B")
		s.SAMMain()
		return s.phonemeindex, s.phonemeLength
	}

	idx1, len1 := run()
	idx2, len2 := run()

	for i := range idx1 {
		if idx1[i] != idx2[i] {
			t.Errorf("phonemeindex[%d] differs: %d vs %d", i, idx1[i], idx2[i])
		}
		if len1[i] != len2[i] {
			t.Errorf("phonemeLength[%d] differs: %d vs %d", i, len1[i], len2[i])
		}
	}
}
