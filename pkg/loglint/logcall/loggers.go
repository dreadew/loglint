package logcall

type Logger struct {
	ImportPath string
	Methods    []string
}

var SupportedLoggers = []Logger{
	{
		ImportPath: "log/slog",
		Methods: []string{
			"Debug", "Info", "Warn", "Error",
			"DebugContext", "InfoContext", "WarnContext", "ErrorContext",
		},
	},
	{
		ImportPath: "go.uber.org/zap",
		Methods: []string{
			"Debug", "Info", "Warn", "Error", "Panic", "Fatal", "DPanic",
		},
	},
	{
		ImportPath: "log",
		Methods: []string{
			"Print", "Printf", "Println",
			"Fatal", "Fatalf", "Fatalln",
			"Panic", "Panicf", "Panicln",
		},
	},
}

func IsLogMethod(importPath, methodName string) bool {
	for _, logger := range SupportedLoggers {
		if logger.ImportPath != importPath {
			continue
		}
		for _, m := range logger.Methods {
			if m == methodName {
				return true
			}
		}
	}
	return false
}
