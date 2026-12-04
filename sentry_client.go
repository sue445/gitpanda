package main

import (
	"fmt"
	"net/http"
	"time"

	"github.com/cockroachdb/errors"
	"github.com/getsentry/sentry-go"
	sentryhttp "github.com/getsentry/sentry-go/http"
	"github.com/sue445/gitpanda/util"
)

// SentryClient wraps sentry
type SentryClient struct {
	dsn     string
	handler *sentryhttp.Handler
}

// Close must be called after NewSentryClient
type Close func()

// NewSentryClient returns new SentryClient instance
func NewSentryClient(dsn string, tags string, debug bool) (*SentryClient, Close, error) {
	if dsn != "" {
		err := sentry.Init(sentry.ClientOptions{
			Dsn:     dsn,
			Release: fmt.Sprintf("gitpanda@%s", Version),
			Debug:   debug,
		})

		if err != nil {
			return nil, nil, errors.WithStack(err)
		}

		m := util.ParseTags(tags)
		if len(m) > 0 {
			sentry.ConfigureScope(func(scope *sentry.Scope) {
				scope.SetTags(m)
			})
		}
	}

	sentryHandler := sentryhttp.New(sentryhttp.Options{
		Repanic: true,
	})

	return &SentryClient{dsn: dsn, handler: sentryHandler}, releaseSentry, nil
}

func releaseSentry() {
	sentry.Flush(2 * time.Second)
}

// HandleFunc wraps handler if necessary
func (s *SentryClient) HandleFunc(handler http.HandlerFunc) http.HandlerFunc {
	if s.dsn == "" {
		return handler
	}

	return s.handler.HandleFunc(handler)
}

// CaptureException send error to sentry if necessary
func (s *SentryClient) CaptureException(err error) {
	if s.dsn != "" {
		sentry.CaptureException(err)
	}
}
