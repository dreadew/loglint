package english

import "log/slog"

func examples() {
	slog.Error("запуск сервера") // want `log message.*must use English`
	slog.Info("starting server")
}
