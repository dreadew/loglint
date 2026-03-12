package tests

import (
	"go/token"
	"testing"

	"github.com/dreadew/loglint/pkg/loglint/logcall"
	"github.com/dreadew/loglint/pkg/loglint/rules"
)

func makeCall(msg string) logcall.LogCall {
	return logcall.LogCall{
		Pos:        token.NoPos,
		MessageArg: nil,
		RawMessage: msg,
	}
}

func TestLowercaseRule_NoViolation(t *testing.T) {
	rule := rules.NewLowercaseRule()

	validMessages := []string{
		"starting server",
		"connection established",
		"request completed",
		"",
	}

	for _, msg := range validMessages {
		violations := rule.Check(makeCall(msg))
		if len(violations) != 0 {
			t.Errorf("expected no violation for %q, got %d", msg, len(violations))
		}
	}
}

func TestLowercaseRule_Violation(t *testing.T) {
	rule := rules.NewLowercaseRule()

	invalidMessages := []string{
		"Starting server on port 8080",
		"Failed to connect to database",
		"Error occurred",
	}

	for _, msg := range invalidMessages {
		violations := rule.Check(makeCall(msg))
		if len(violations) == 0 {
			t.Errorf("expected violation for %q, got none", msg)
		}
	}
}

func TestEnglishOnlyRule_NoViolation(t *testing.T) {
	rule := rules.NewEnglishOnlyRule()

	validMessages := []string{
		"starting server",
		"connection established",
		"",
		"error 404 not found",
		"user ID: 42",
	}

	for _, msg := range validMessages {
		violations := rule.Check(makeCall(msg))
		if len(violations) != 0 {
			t.Errorf("expected no violation for %q, got %d", msg, len(violations))
		}
	}
}

func TestEnglishOnlyRule_Violation(t *testing.T) {
	rule := rules.NewEnglishOnlyRule()

	invalidMessages := []string{
		"запуск сервера",
		"ошибка подключения к базе данных",
		"сервер запущен",
	}

	for _, msg := range invalidMessages {
		violations := rule.Check(makeCall(msg))
		if len(violations) == 0 {
			t.Errorf("expected violation for %q, got none", msg)
		}
	}
}

func TestNoSpecialCharsRule_NoViolation(t *testing.T) {
	rule := rules.NewNoSpecialCharsRule()

	validMessages := []string{
		"starting server",
		"connection established",
		"",
		"request completed in 100ms",
	}

	for _, msg := range validMessages {
		violations := rule.Check(makeCall(msg))
		if len(violations) != 0 {
			t.Errorf("expected no violation for %q, got %d", msg, len(violations))
		}
	}
}

func TestNoSpecialCharsRule_Violation(t *testing.T) {
	rule := rules.NewNoSpecialCharsRule()

	invalidMessages := []string{
		"server started!",
		"connection failed!!!",
		"warning: something went wrong",
		"server started \U0001F680",
	}

	for _, msg := range invalidMessages {
		violations := rule.Check(makeCall(msg))
		if len(violations) == 0 {
			t.Errorf("expected violation for %q, got none", msg)
		}
	}
}

func TestSensitiveDataRule_NoViolation(t *testing.T) {
	patterns := []string{"password", "token", "api_key", "secret"}
	rule := rules.NewSensitiveDataRule(patterns)

	validMessages := []string{
		"user authenticated successfully",
		"api request completed",
		"bearer claim validated",
		"",
	}

	for _, msg := range validMessages {
		violations := rule.Check(makeCall(msg))
		if len(violations) != 0 {
			t.Errorf("expected no violation for %q, got %d", msg, len(violations))
		}
	}
}

func TestSensitiveDataRule_Violation(t *testing.T) {
	patterns := []string{"password", "token", "api_key", "secret"}
	rule := rules.NewSensitiveDataRule(patterns)

	invalidMessages := []string{
		"user password: abc",
		"api_key=xyz",
		"token: bearer 123",
		"user secret revealed",
	}

	for _, msg := range invalidMessages {
		violations := rule.Check(makeCall(msg))
		if len(violations) == 0 {
			t.Errorf("expected violation for %q, got none", msg)
		}
	}
}

func TestSensitiveDataRule_CaseInsensitive(t *testing.T) {
	patterns := []string{"password"}
	rule := rules.NewSensitiveDataRule(patterns)

	msgs := []string{"USER PASSWORD: secret", "Password reset link", "PASSWORD=abc"}
	for _, msg := range msgs {
		violations := rule.Check(makeCall(msg))
		if len(violations) == 0 {
			t.Errorf("expected violation for %q (case-insensitive), got none", msg)
		}
	}
}
