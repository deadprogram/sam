package config

import "testing"

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Speed != 72 {
		t.Errorf("expected Speed=72, got %d", cfg.Speed)
	}
	if cfg.Pitch != 64 {
		t.Errorf("expected Pitch=64, got %d", cfg.Pitch)
	}
	if cfg.Mouth != 128 {
		t.Errorf("expected Mouth=128, got %d", cfg.Mouth)
	}
	if cfg.Throat != 128 {
		t.Errorf("expected Throat=128, got %d", cfg.Throat)
	}
	if cfg.Sing != false {
		t.Errorf("expected Sing=false, got %v", cfg.Sing)
	}
	if cfg.Debug != false {
		t.Errorf("expected Debug=false, got %v", cfg.Debug)
	}
}

func TestSetSpeed(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SetSpeed(100)
	if cfg.Speed != 100 {
		t.Errorf("expected Speed=100, got %d", cfg.Speed)
	}
}

func TestSetPitch(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SetPitch(80)
	if cfg.Pitch != 80 {
		t.Errorf("expected Pitch=80, got %d", cfg.Pitch)
	}
}

func TestSetMouth(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SetMouth(200)
	if cfg.Mouth != 200 {
		t.Errorf("expected Mouth=200, got %d", cfg.Mouth)
	}
}

func TestSetThroat(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SetThroat(50)
	if cfg.Throat != 50 {
		t.Errorf("expected Throat=50, got %d", cfg.Throat)
	}
}

func TestEnableSingmode(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.Sing {
		t.Fatal("expected Sing=false before enabling")
	}
	cfg.EnableSingmode()
	if !cfg.Sing {
		t.Errorf("expected Sing=true after EnableSingmode()")
	}
}

func TestDefaultConfig_IsIndependent(t *testing.T) {
	// Each call to DefaultConfig should return a fresh, independent struct.
	a := DefaultConfig()
	b := DefaultConfig()
	a.SetSpeed(10)
	if b.Speed == 10 {
		t.Error("modifying one DefaultConfig result should not affect another")
	}
}
