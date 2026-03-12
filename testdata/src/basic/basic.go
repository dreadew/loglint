package basic

import "log/slog"

func slogExamples() {
	slog.Info("Starting server on port 8080") // want `log message.*must start with a lowercase letter`

	slog.Info("starting server on port 8080")

	slog.Warn("server started!") // want `log message.*must not contain special characters`

	slog.Warn("server started")

	slog.Info("user password found") // want `log message.*may contain sensitive data`

	slog.Info("user logged in")
}
