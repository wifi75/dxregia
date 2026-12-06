package main

import (
	"sync"
	"time"
	"unicode/utf8"
)

// Chi ha il bot collegato può scrivere un suggerimento al sysop: /suggest testo. Al massimo 3 l'ora per chat, 500 caratteri.
var suggestState struct {
	sync.Mutex
	sent map[int64][]time.Time
}

func telegramUserSuggestion(root string, user telegramUser, chat int64, text, lang string) string {
	if text == "" {
		return rich(utr(lang, "sg.usage"))
	}
	if utf8.RuneCountInString(text) > 500 {
		text = string([]rune(text)[:500])
	}
	now := time.Now()
	suggestState.Lock()
	if suggestState.sent == nil {
		suggestState.sent = map[int64][]time.Time{}
	}
	suggestState.sent[chat] = recent(suggestState.sent[chat], time.Hour, now)
	if len(suggestState.sent[chat]) >= 3 {
		suggestState.Unlock()
		return rich(utr(lang, "sg.toomany"))
	}
	suggestState.sent[chat] = append(suggestState.sent[chat], now)
	suggestState.Unlock()
	go telegramNotify(root, "suggestion", rich("<b>Suggerimento da "+esc(user.Call)+"</b> (dal bot Telegram)", "", esc(text)))
	return rich(utr(lang, "sg.ok"))
}
