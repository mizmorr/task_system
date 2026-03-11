package middleware

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
	otelprometheus "go.opentelemetry.io/otel/exporters/prometheus"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	semconv "go.opentelemetry.io/otel/semconv/v1.40.0"
)

const appName = "task-service"

type ShutdownFunc = func(ctx context.Context) error

func SetupMeterProvider(reg prometheus.Registerer) (metric.MeterProvider, ShutdownFunc, error) {
	// Create an OpenTelemetry Resource description.
	//
	// See https://opentelemetry.io/docs/languages/go/resources/
	appResource, err := resource.Merge(
		resource.Default(),
		resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceNameKey.String(appName),
		),
	)
	if err != nil {
		return nil, nil, err
	}

	// Create Prometheus exporter and given registerer.
	exp, err := otelprometheus.New(
		otelprometheus.WithRegisterer(reg),
	)
	if err != nil {
		return nil, nil, err
	}

	mp := sdkmetric.NewMeterProvider(
		sdkmetric.WithResource(appResource),
		sdkmetric.WithReader(exp),
	)
	return mp, func(ctx context.Context) error {
		// Flush collected metrics.
		_ = mp.ForceFlush(ctx)
		return mp.Shutdown(ctx)
	}, nil
}
