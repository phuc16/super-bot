package events

import (
	"testing"

	"github.com/bwmarrin/discordgo"
)

func TestAuthorFilterIgnore(t *testing.T) {
	const self = "1000000000000000001"
	const allowedBot = "1249619368174948443"
	const otherBot = "1333391121912430592"

	filter := newAuthorFilter([]string{allowedBot})

	tests := []struct {
		name   string
		author *discordgo.User
		want   bool
	}{
		{"nil author", nil, true},
		{"human", &discordgo.User{ID: "1", Bot: false}, false},
		{"allowed bot", &discordgo.User{ID: allowedBot, Bot: true}, false},
		{"other bot", &discordgo.User{ID: otherBot, Bot: true}, true},
		{"own bot even if allowed", &discordgo.User{ID: self, Bot: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := filter.ignore(tt.author, self); got != tt.want {
				t.Errorf("ignore = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAuthorFilterNeverAllowsSelf(t *testing.T) {
	const self = "1249619368174948443"
	filter := newAuthorFilter([]string{self})

	if !filter.ignore(&discordgo.User{ID: self, Bot: true}, self) {
		t.Error("own bot must always be ignored, even when listed in the allow list")
	}
}

func TestAuthorFilterEmptyAllowListIgnoresAllBots(t *testing.T) {
	filter := newAuthorFilter(nil)

	if !filter.ignore(&discordgo.User{ID: "1249619368174948443", Bot: true}, "1000000000000000001") {
		t.Error("with no allow list every bot must be ignored (previous behaviour)")
	}
}
