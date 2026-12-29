package events

import "github.com/bwmarrin/discordgo"

type authorFilter struct {
	allowedBots map[string]struct{}
}

func newAuthorFilter(allowedBotIDs []string) authorFilter {
	allowed := make(map[string]struct{}, len(allowedBotIDs))
	for _, id := range allowedBotIDs {
		allowed[id] = struct{}{}
	}
	return authorFilter{allowedBots: allowed}
}

// ignore reports whether a message from author must be skipped: bots are
// ignored unless listed in the allow list, and the bot's own messages are
// always ignored so it can never react to itself.
func (f authorFilter) ignore(author *discordgo.User, selfID string) bool {
	if author == nil {
		return true
	}
	if selfID != "" && author.ID == selfID {
		return true
	}
	if !author.Bot {
		return false
	}
	_, allowed := f.allowedBots[author.ID]
	return !allowed
}

func selfID(s *discordgo.Session) string {
	if s == nil || s.State == nil || s.State.User == nil {
		return ""
	}
	return s.State.User.ID
}
