package config

import (
	"reflect"
	"testing"
)

func TestParseIDList(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		want    []string
		wantErr bool
	}{
		{"empty", "", nil, false},
		{"whitespace only", "  ,  , ", nil, false},
		{"single", "1249619368174948443", []string{"1249619368174948443"}, false},
		{"list with spaces", " 1249619368174948443 , 1333391121912430592 ", []string{"1249619368174948443", "1333391121912430592"}, false},
		{"duplicates removed", "1249619368174948443,1249619368174948443", []string{"1249619368174948443"}, false},
		{"not a snowflake", "abc", nil, true},
		{"too short", "12345", nil, true},
		{"one bad among good", "1249619368174948443,oops", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseIDList(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func setRequiredEnv(t *testing.T) {
	t.Helper()
	t.Setenv("DISCORD_TOKEN", "test-token")
	t.Setenv("DISCORD_GUILD_ID", "guild-1")
	t.Setenv("OPENAI_API_KEY", "sk-test")
	t.Setenv("DB_PASSWORD", "pw")
	t.Setenv("GPT_DAILY_BUDGET_USD", "1")
}

func TestLoad_AllowedBotIDs(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("ALLOWED_BOT_IDS", "1249619368174948443, 1333391121912430592")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := []string{"1249619368174948443", "1333391121912430592"}
	if !reflect.DeepEqual(cfg.AllowedBotIDs, want) {
		t.Errorf("AllowedBotIDs = %v, want %v", cfg.AllowedBotIDs, want)
	}
}

func TestLoad_AllowedBotIDsUnsetIsEmpty(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("ALLOWED_BOT_IDS", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cfg.AllowedBotIDs) != 0 {
		t.Errorf("AllowedBotIDs = %v, want empty", cfg.AllowedBotIDs)
	}
}

func TestLoad_AllowedBotIDsInvalidFailsFast(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("ALLOWED_BOT_IDS", "1249619368174948443,not-an-id")

	if _, err := Load(); err == nil {
		t.Fatal("expected error for a malformed ALLOWED_BOT_IDS entry, got nil")
	}
}
