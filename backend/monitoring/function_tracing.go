package monitoring

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func StartSpan(
	ctx context.Context,
	operation string,
) (context.Context, trace.Span) {
	return otel.Tracer("ai-classroom.functions").
		Start(ctx, operation)
}

func EndSpan(span trace.Span, err error) {
	if err != nil {
		span.SetStatus(codes.Error, "Operation failed")
	}

	span.End()
}
