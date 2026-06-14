package patterns

import "fmt"

type Logger interface {
	Info(message string)
	Error(message string)
}

//
// Adaptee (Legado)
// NÃO DEVE SER MODIFICADO
//

type LegacyLogger struct{}

func (l LegacyLogger) Log(level string, text string) {
	fmt.Printf("[%s] %s\n", level, text)
}

//
// Adapter
//

type LegacyLoggerAdapter struct {
	legacy LegacyLogger
}

func NewLegacyLoggerAdapter(legacy LegacyLogger) Logger {
	return &LegacyLoggerAdapter{
		legacy: legacy,
	}
}

func (a *LegacyLoggerAdapter) Info(message string) {
	a.legacy.Log("INFO", message)
}

func (a *LegacyLoggerAdapter) Error(message string) {
	a.legacy.Log("ERROR", message)
}

//
// Client
//

type Application struct {
	logger Logger
}

func NewApplication(logger Logger) *Application {
	return &Application{
		logger: logger,
	}
}

func (a *Application) Run() {
	a.logger.Info("Iniciando aplicação")
	a.logger.Error("Falha ao conectar no banco")
}

func main() {
	legacy := LegacyLogger{}

	logger := NewLegacyLoggerAdapter(legacy)

	app := NewApplication(logger)

	app.Run()
}
