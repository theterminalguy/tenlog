package tenlog

import (
	"log"
	"time"

	"github.com/getsentry/sentry-go"
)

type sentryConfig struct{}

func NewSentryLogger(dsn string) *sentryConfig {
	return &sentryConfig{}
}

func (*sentryConfig) Store(l string) {
	err := sentry.Init(sentry.ClientOptions{
		Dsn:              loggerDsn,
		TracesSampleRate: 1.0,
	})
	if err != nil {
		log.Fatalf("sentry.Init: %s", err)
	}
	defer sentry.Flush(2 * time.Second)
	sentry.CaptureMessage(l)
}
