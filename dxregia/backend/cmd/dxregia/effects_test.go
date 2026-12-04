package main

import (
	"testing"
)

func TestEffectsDefaultOff(t *testing.T) {
	cfg := readEffects(t.TempDir())
	if cfg != (effectsConfig{}) {
		t.Fatalf("senza file gli effetti devono essere spenti: %+v", cfg)
	}
}
