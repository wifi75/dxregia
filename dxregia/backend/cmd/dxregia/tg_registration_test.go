package main

import "testing"

// L'avviso di nuova registrazione è acceso di fabbrica e si spegne solo con MuteRegistration.
func TestTelegramRegistrationDefaultOn(t *testing.T) {
	if !(telegramConfig{}).wants("registration") {
		t.Fatal("registration notice must be on by default")
	}
	if (telegramConfig{MuteRegistration: true}).wants("registration") {
		t.Fatal("registration notice must turn off when muted")
	}
}
