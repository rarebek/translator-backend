package requestlog

import (
	"io"
	"net"
	"net/http"
	"time"

	"github.com/logdyhq/logdy-core/logdy"
	"github.com/rs/zerolog"

	ctxUtil "myapp/util/ctx"
)

var globalLogdyLogger logdy.Logdy

// SetLogdyLogger sets the global Logdy logger for structured logging
func SetLogdyLogger(logger logdy.Logdy) {
	globalLogdyLogger = logger
}

// Middleware returns a middleware that logs HTTP requests
func Middleware(logger *zerolog.Logger) func(next http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			le := &logEntry{
				RequestID:         ctxUtil.RequestID(r.Context()),
				ReceivedTime:      start,
				RequestMethod:     r.Method,
				RequestURL:        r.URL.String(),
				RequestHeaderSize: headerSize(r.Header),
				UserAgent:         r.UserAgent(),
				Referer:           r.Referer(),
				Proto:             r.Proto,
				RemoteIP:          ipFromHostPort(r.RemoteAddr),
			}

			if addr, ok := r.Context().Value(http.LocalAddrContextKey).(net.Addr); ok {
				le.ServerIP = ipFromHostPort(addr.String())
			}

			rcc := &readCounterCloser{r: r.Body}
			r.Body = rcc
			w2 := &responseStats{w: w}

			next.ServeHTTP(w2, r)

			le.Latency = time.Since(start)
			if rcc.err == nil && rcc.r != nil {
				io.Copy(io.Discard, rcc)
			}
			le.RequestBodySize = rcc.n
			le.Status = w2.code
			if le.Status == 0 {
				le.Status = http.StatusOK
			}
			le.ResponseHeaderSize, le.ResponseBodySize = w2.size()

			// Choose log level based on status code
			logEvent := logger.Info()
			level := "info"
			if le.Status >= 500 {
				logEvent = logger.Error()
				level = "error"
			} else if le.Status >= 400 {
				logEvent = logger.Warn()
				level = "warn"
			}

			logEvent.
				Str("request_id", le.RequestID).
				Time("received_time", le.ReceivedTime).
				Str("method", le.RequestMethod).
				Str("url", le.RequestURL).
				Int64("header_size", le.RequestHeaderSize).
				Int64("body_size", le.RequestBodySize).
				Str("agent", le.UserAgent).
				Str("referer", le.Referer).
				Str("proto", le.Proto).
				Str("remote_ip", le.RemoteIP).
				Str("server_ip", le.ServerIP).
				Int("status", le.Status).
				Int64("resp_header_size", le.ResponseHeaderSize).
				Int64("resp_body_size", le.ResponseBodySize).
				Dur("latency", le.Latency).
				Msg("HTTP request")

			// Send structured log to Logdy
			if globalLogdyLogger != nil {
				globalLogdyLogger.Log(logdy.Fields{
					"type":              "http_request",
					"level":             level,
					"request_id":        le.RequestID,
					"received_time":     le.ReceivedTime.Format(time.RFC3339),
					"method":            le.RequestMethod,
					"url":               le.RequestURL,
					"status":            le.Status,
					"latency_ms":        le.Latency.Milliseconds(),
					"latency":           le.Latency.String(),
					"remote_ip":         le.RemoteIP,
					"server_ip":         le.ServerIP,
					"user_agent":        le.UserAgent,
					"referer":           le.Referer,
					"proto":             le.Proto,
					"req_header_bytes":  le.RequestHeaderSize,
					"req_body_bytes":    le.RequestBodySize,
					"resp_header_bytes": le.ResponseHeaderSize,
					"resp_body_bytes":   le.ResponseBodySize,
				})
			}
		})
	}
}
