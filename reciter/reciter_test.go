package reciter

import (
	"testing"

	"github.com/deadprogram/sam/config"
)

func makeInput(s string) []byte {
	buf := make([]byte, 256)
	copy(buf, []byte(s))
	return buf
}

// TextToPhonemes with an input that ends immediately with '[' should succeed.
// The reciter always inserts a leading space, so the end-of-buffer marker (155)
// will appear at index 1 (after the implicit space byte).
func TestTextToPhonemes_EmptyInput(t *testing.T) {
	rec := Reciter{}
	cfg := config.DefaultConfig()
	input := makeInput("[")

	ok := rec.TextToPhonemes(input, cfg)
	if !ok {
		t.Fatal("expected TextToPhonemes to return true for '[' input")
	}
	// The reciter prepends a space to inputtemp, so the terminator lands at [1].
	if input[1] != 155 {
		t.Errorf("expected end marker 155 at index 1, got %d", input[1])
	}
}

// TextToPhonemes should convert "HELLO" to phonemes, return true, and write
// the end-of-buffer marker (155) somewhere in the output buffer.
func TestTextToPhonemes_Hello(t *testing.T) {
	rec := Reciter{}
	cfg := config.DefaultConfig()
	input := makeInput("HELLO[")

	ok := rec.TextToPhonemes(input, cfg)
	if !ok {
		t.Fatal("expected TextToPhonemes to return true for 'HELLO' input")
	}

	// The output (written back into input) must contain the end marker.
	found := false
	for _, b := range input {
		if b == 155 {
			found = true
			break
		}
	}
	if !found {
		t.Error("output buffer does not contain end marker 155")
	}
}

// TextToPhonemes should produce non-empty phoneme output for a non-trivial word.
func TestTextToPhonemes_OutputNonEmpty(t *testing.T) {
	rec := Reciter{}
	cfg := config.DefaultConfig()
	input := makeInput("HELLO[")

	rec.TextToPhonemes(input, cfg)

	// There should be at least one phoneme byte before the terminator.
	if input[0] == 155 {
		t.Error("expected at least one phoneme before the end marker for 'HELLO'")
	}
}

// TextToPhonemes should handle a single common word without panicking and
// produce a deterministic result across calls.
func TestTextToPhonemes_Deterministic(t *testing.T) {
	cfg := config.DefaultConfig()

	run := func() []byte {
		rec := Reciter{}
		input := makeInput("SAM[")
		rec.TextToPhonemes(input, cfg)
		out := make([]byte, 256)
		copy(out, input)
		return out
	}

	first := run()
	second := run()

	for i, b := range first {
		if b != second[i] {
			t.Errorf("non-deterministic output at index %d: %d vs %d", i, b, second[i])
		}
	}
}

// TextToPhonemes should handle a longer sentence without panicking.
func TestTextToPhonemes_Sentence(t *testing.T) {
	rec := Reciter{}
	cfg := config.DefaultConfig()
	input := makeInput("HELLO WORLD[")

	ok := rec.TextToPhonemes(input, cfg)
	if !ok {
		t.Fatal("expected TextToPhonemes to return true for 'HELLO WORLD'")
	}
}
