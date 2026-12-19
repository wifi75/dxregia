package main

import (
	"context"
	"testing"
)

// I test non devono interrogare il DNS vero: ogni dominio esiste, salvo quelli che un test dichiara inesistenti.
func init() {
	emailDomainCheck = func(context.Context, string) (bool, bool) { return true, true }
}

func TestEmailDomainRejectedOnlyWhenCertainlyMissing(t *testing.T) {
	saved := emailDomainCheck
	defer func() { emailDomainCheck = saved }()
	cases := []struct {
		name          string
		exists, known bool
		want          bool
	}{
		{"dominio vero", true, true, true},
		{"dominio che non esiste (gmial.com)", false, true, false},
		{"DNS che non risponde: non si blocca nessuno", false, false, true},
	}
	for _, c := range cases {
		emailDomainCheck = func(context.Context, string) (bool, bool) { return c.exists, c.known }
		if got := emailDomainExists(context.Background(), "mario@esempio.it"); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	if emailDomainExists(context.Background(), "senza-chiocciola") {
		t.Error("senza chiocciola non è un'email")
	}
}
