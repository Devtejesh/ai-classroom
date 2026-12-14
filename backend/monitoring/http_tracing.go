package monitoring

import (
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type tracedTransport struct {
	operation string
	base      http.RoundTripper
}

func TracedTransport(operation string) http.RoundTripper {
	return &tracedTransport{
		operation: operation,
		base:      http.DefaultTransport,
	}
}

func (t *tracedTransport) RoundTrip(
	req *http.Request,
) (*http.Response, error) {

	ctx, span := otel.Tracer("ai-classroom.http").Start(
		req.Context(),
		t.operation+" "+req.Method,
		trace.WithSpanKind(trace.SpanKindClient),
	)

	defer span.End()

	span.SetAttributes(
		attribute.String("http.request.method", req.Method),
		attribute.String("server.address", req.URL.Hostname()),
	)

	res, err := t.base.RoundTrip(req.Clone(ctx))

	if err != nil {
		span.SetStatus(codes.Error, "HTTP transport failed")
		return nil, err
	}

	span.SetAttributes(
		attribute.Int("http.response.status_code", res.StatusCode),
	)

	if res.StatusCode >= 400 {
		span.SetStatus(codes.Error, "HTTP request failed")
	}

	return res, nil
}
