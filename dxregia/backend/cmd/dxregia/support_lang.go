package main

import "strings"

// supportLang è la lingua dell'email di supporto: quella scritta sulla scheda del partner; se manca, quella del suo paese ricavata
// dal prefisso del nominativo; se non si riconosce, l'inglese. La Svizzera ha quattro lingue: lì si scrive sempre in inglese, qualunque lingua abbia la scheda.
func supportLang(entry partner) string {
	if strings.HasPrefix(strings.ToUpper(strings.TrimSpace(entry.Call)), "HB") {
		return "en"
	}
	if lang := normalizeLang(entry.Lang); lang != "" {
		return lang
	}
	return langFromCallsign(entry.Call)
}

var callsignLanguages = []struct {
	lang     string
	prefixes []string
}{
	{"it", []string{"I"}},
	{"es", []string{"EA", "EB", "EC", "ED", "EE", "EF", "EG", "EH", "AM", "AN", "AO", "LU", "LW", "AY", "AZ", "CE", "CA", "CB", "CC", "CD", "CX", "CV", "CW", "HK", "HJ", "HC", "HD", "OA", "OB", "OC", "XE", "XA", "XB", "XC", "XD", "XF", "YV", "YW", "YX", "YY", "CO", "CL", "CM", "HI", "TG", "TD", "YS", "HR", "HQ", "YN", "H6", "H7", "TI", "TE", "HP", "HO", "CP", "ZP"}},
	{"de", []string{"DA", "DB", "DC", "DD", "DE", "DF", "DG", "DH", "DI", "DJ", "DK", "DL", "DM", "DN", "DO", "DP", "DQ", "DR", "OE"}},
	{"fr", []string{"F", "TK", "TM", "HW", "HX", "HY"}},
	{"pt", []string{"CT", "CS", "CQ", "CR", "PY", "PP", "PQ", "PR", "PS", "PT", "PU", "PV", "PW", "PX", "ZV", "ZW", "ZX", "ZY", "ZZ"}},
}

func langFromCallsign(call string) string {
	call = strings.ToUpper(strings.TrimSpace(call))
	if strings.HasPrefix(call, "HB") {
		return "en"
	}
	for _, group := range callsignLanguages {
		for _, prefix := range group.prefixes {
			if strings.HasPrefix(call, prefix) {
				return group.lang
			}
		}
	}
	return "en"
}
