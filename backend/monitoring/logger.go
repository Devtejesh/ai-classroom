package monitoring

import (
	"io"
	"log/slog"
	"os"
)

func SetupLogger() (*os.File, error) {

	err := os.MkdirAll("logs", 0755)
	if err != nil {
		return nil, err
	}

	file, err := os.OpenFile(
		"logs/app.log",
		os.O_CREATE|os.O_WRONLY|os.O_APPEND,
		0644,
	)
	if err != nil {
		return nil, err
	}

	writer := io.MultiWriter(os.Stdout, file)

	logger := slog.New(slog.NewJSONHandler(writer, nil))

	slog.SetDefault(logger)

	return file, nil
}
