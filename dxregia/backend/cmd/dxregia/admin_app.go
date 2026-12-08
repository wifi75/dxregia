package main

import "bytes"

// adminIndex adatta la pagina principale all'app installabile del pannello di amministrazione.
func adminIndex(page []byte) []byte {
	for _, swap := range [][2]string{
		{`<link rel="manifest" href="/site.webmanifest">`, `<link rel="manifest" href="/admin.webmanifest">`},
		{`<link rel="apple-touch-icon" href="/apple-touch-icon.png">`, `<link rel="apple-touch-icon" href="/admin-apple-touch-icon.png">`},
		{`<meta name="apple-mobile-web-app-title" content="DXRegia">`, `<meta name="apple-mobile-web-app-title" content="DXRegia Admin">`},
		{`<meta name="theme-color" content="#143a60">`, `<meta name="theme-color" content="#b8650d">`},
		{`<meta name="theme-color" content="#ffffff">`, `<meta name="theme-color" content="#b8650d">`},
	} {
		page = bytes.Replace(page, []byte(swap[0]), []byte(swap[1]), 1)
	}
	return page
}
