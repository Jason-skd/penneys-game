package main

import (
	"log/slog"
	"os"

	"github.com/Jason-skd/penneys-game/internal/logger"
	"github.com/Jason-skd/penneys-game/internal/penneys"
	"github.com/golang-cz/devslog"
)

func main() {
	slog.SetDefault(slog.New(devslog.NewHandler(os.Stdout, &devslog.Options{StringIndentation: true})))

	experiment := penneys.NewExperimentRunner(100000)
	result, errs := experiment.Experiment()
	if len(errs) != 0 {
		for _, err := range errs {
			slog.Error("experiment", logger.ErrAttr(err))
		}
	}
	formatted, err := penneys.FormatResult(result)
	if err != nil {
		slog.Error("format", logger.ErrAttr(err))
	}
	println(formatted)
}
