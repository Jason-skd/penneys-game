package logger

import (
	"fmt"
	"log/slog"
	"strings"

	pkgerrors "github.com/pkg/errors"
)

type stackTracer interface {
	StackTrace() pkgerrors.StackTrace
}

func ErrAttr(err error) slog.Attr {
	if err == nil {
		return slog.Attr{}
	}

	attrs := []any{
		slog.String("msg", err.Error()),
		slog.String("cause", pkgerrors.Cause(err).Error()),
	}

	var st stackTracer
	for cur := err; cur != nil; cur = pkgerrors.Unwrap(cur) {
		if t, ok := cur.(stackTracer); ok {
			st = t
			break
		}
	}

	if st != nil {
		frames := st.StackTrace()
		const maxFrames = 5
		if len(frames) > maxFrames {
			frames = frames[:maxFrames]
		}

		lines := make([]string, len(frames))
		for i, frame := range frames {
			lines[i] = fmt.Sprintf("%v", frame)
		}

		attrs = append(attrs, slog.String("stack", strings.Join(lines, "\n")))
	}

	return slog.Group("error", attrs...)
}
