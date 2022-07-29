package tenlog

import (
	"log"
	"time"

	"github.com/getsentry/sentry-go"
)

type sentryConfig struct {
	dsn string
}

func NewSentryLogger(dsn string) *sentryConfig {
	return &sentryConfig{
		dsn: dsn,
	}
}

func (s *sentryConfig) Write(l string) {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              s.dsn,
		TracesSampleRate: 1.0,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
	defer sentry.Flush(2 * time.Second)
	sentry.CaptureMessage(l)
}
