package server

import (
	"net/http"
	"regexp"
)

// The chat apps that show a card under a link. They can't sign in: without
// this the card shows the sign-in's error page.
var chats = regexp.MustCompile(`(?i)discordbot|slackbot|twitterbot|telegrambot|whatsapp|facebookexternalhit|linkedinbot|signal|synapse|mastodon`)

func fromChat(r *http.Request) bool {
	return (r.Method == http.MethodGet || r.Method == http.MethodHead) && chats.MatchString(r.UserAgent())
}

// card says what is behind a link, the same to everyone: nobody signed in.
func (s *Server) card(w http.ResponseWriter, r *http.Request) {
	c := struct{ Title, Text, URL, Image string }{
		"RPCU Jobs", "Searching bots that look for jobs and post them on Discord.", s.cfg.PublicURL + r.URL.Path, s.cfg.PublicURL + "/static/app-icon.png",
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := s.previewPage.Execute(w, c); err != nil {
		s.log.Warn("render card", "error", err)
	}
}
