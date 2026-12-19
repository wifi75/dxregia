package main

import "testing"

func TestSupportLangFromCardOrCallsign(t *testing.T) {
	cases := map[string]string{
		"IZ0AWG-6": "it", "IU3WJQ-7": "it", "EA3CV-2": "es", "LU9DA-4": "es", "DL1ABC-2": "de", "OE1XYZ-1": "de", "F4ABC-2": "fr",
		"CT1ABC-3": "pt", "PY2ABC-1": "pt", "HB9HJI-2": "en", "M0KGX-3": "en", "N2KI": "en", "7N4TWL-7": "en", "9V1GH-2": "en", "": "en",
	}
	for call, want := range cases {
		if got := supportLang(partner{partnerDetails: partnerDetails{Call: call}}); got != want {
			t.Errorf("%s: %s invece di %s", call, got, want)
		}
	}
	if got := supportLang(partner{partnerDetails: partnerDetails{Call: "IZ0AWG-6", Lang: "de"}}); got != "de" {
		t.Errorf("la lingua della scheda vince sul prefisso: %s", got)
	}
	if got := supportLang(partner{partnerDetails: partnerDetails{Call: "HB9HJI-2", Lang: "de"}}); got != "en" {
		t.Errorf("Svizzera: sempre inglese: %s", got)
	}
}
