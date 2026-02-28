package main

import (
	"log/slog"

	"github.com/Jason-skd/penneys-game/internal/logger"
	"github.com/Jason-skd/penneys-game/internal/penneys"
)

func main() {
	experiment := penneys.NewExperimentRunner(100000)
	_, err := experiment.Experiment()
	if err != nil {
		slog.Error("experiment", logger.ErrAttr(err))
	}
	formatted, err := experiment.FormatResult()
	if err != nil {
		slog.Error("format", logger.ErrAttr(err))
	}
	println(formatted)
}
