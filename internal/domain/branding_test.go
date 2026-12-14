package domain

import (
	"strings"
	"testing"
)

func TestServiceIdentityAndLoginMessageUseTopGramBrand(t *testing.T) {
	serviceUser := OfficialSystemUser()
	// No Username by design -- see OfficialSystemUser's doc comment: real
	// Telegram's own 777000 isn't @-addressable either.
	if serviceUser.FirstName != "TopGram" || serviceUser.Username != "" {
		t.Fatalf("service user = %+v, want TopGram identity with no username", serviceUser)
	}
	message, err := OfficialLoginCodeMessage(42, "", "12345", 1)
	if err != nil {
		t.Fatalf("build login message: %v", err)
	}
	if !strings.Contains(message.Body, "TopGram") || strings.Contains(strings.ToLower(message.Body), "telegram") {
		t.Fatalf("login message exposes wrong brand: %q", message.Body)
	}
}
