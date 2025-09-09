package tracer

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	tracesdk "go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.17.0"
	"go.opentelemetry.io/otel/trace"
)

type Tracer interface {
	Start(ctx context.Context, spanName string, opts ...trace.SpanStartOption) (context.Context, trace.Span)
	SetSpanError(span *trace.Span, message string, err error)
	SetStructSpanAttributes(span *trace.Span, prefix string, data interface{})
	Close()
}

type TracerModule struct {
	tracerProvider *tracesdk.TracerProvider
	serviceName    string
}

type TracerConfig struct {
	EndpointURL string
	ServiceName string
}

func New(cfg *TracerConfig) (Tracer, error) {
	tp, err := initTracerProvider(cfg)
	if err != nil {
		log.Error().Msg(err.Error())
		return nil, err
	}

	return &TracerModule{
		tracerProvider: tp,
		serviceName:    cfg.ServiceName,
	}, nil
}

func initTracerProvider(cfg *TracerConfig) (*tracesdk.TracerProvider, error) {
	ctx := context.Background()

	client := otlptracehttp.NewClient(
		otlptracehttp.WithEndpointURL(cfg.EndpointURL),
		otlptracehttp.WithInsecure(),
	)

	exp, err := otlptrace.New(ctx, client)
	if err != nil {
		return nil, fmt.Errorf("failed to create OTLP trace exporter: %w", err)
	}

	tp := tracesdk.NewTracerProvider(
		tracesdk.WithBatcher(exp),
		tracesdk.WithResource(resource.NewWithAttributes(
			semconv.SchemaURL,
			semconv.ServiceName(cfg.ServiceName),
		)),
	)

	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(
		propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	)

	return tp, nil
}

func (o *TracerModule) Start(ctx context.Context, spanName string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	if o.tracerProvider == nil {
		return ctx, trace.SpanFromContext(ctx)
	}

	tracer := o.tracerProvider.Tracer(o.serviceName)
	ctx, span := tracer.Start(ctx, spanName, opts...)
	return ctx, span
}

// Set span status to error and record the error
func (o *TracerModule) SetSpanError(span *trace.Span, message string, err error) {
	if span == nil || err == nil {
		return
	}
	(*span).SetStatus(codes.Error, message)
	(*span).RecordError(err)
}

func (o *TracerModule) setAttributes(span *trace.Span, prefix string, v reflect.Value) {
	if v.Kind() == reflect.Ptr && !v.IsNil() {
		v = v.Elem()
	}

	if v.Kind() != reflect.Struct {
		return
	}

	t := v.Type()

	for i := 0; i < v.NumField(); i++ {
		field := t.Field(i)
		fieldName := field.Name
		fieldValue := v.Field(i)

		fullFieldName := prefix + "." + fieldName
		var attr attribute.KeyValue

		switch fieldValue.Kind() {
		case reflect.String:
			attr = attribute.String(fullFieldName, fieldValue.String())
		case reflect.Ptr:
			if !fieldValue.IsNil() {
				elem := fieldValue.Elem()
				switch elem.Kind() {
				case reflect.String:
					attr = attribute.String(fullFieldName, elem.String())
				case reflect.Struct:
					o.setAttributes(span, fullFieldName, elem)
					continue
				}
			} else {
				attr = attribute.String(fullFieldName, "<nil>")
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			attr = attribute.Int64(fullFieldName, fieldValue.Int())
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			attr = attribute.Int64(fullFieldName, int64(fieldValue.Uint()))
		case reflect.Bool:
			attr = attribute.Bool(fullFieldName, fieldValue.Bool())
		case reflect.Struct:
			if field.Type == reflect.TypeOf(time.Time{}) {
				attr = attribute.String(fullFieldName, fieldValue.Interface().(time.Time).Format(time.RFC3339))
			} else {
				o.setAttributes(span, fullFieldName, fieldValue)
				continue
			}
		case reflect.Slice:
			for j := 0; j < fieldValue.Len(); j++ {
				sliceElem := fieldValue.Index(j)
				if sliceElem.Kind() == reflect.Ptr || sliceElem.Kind() == reflect.Struct {
					o.setAttributes(span, fmt.Sprintf("%s[%d]", fullFieldName, j), sliceElem)
				}
			}
			continue
		}

		(*span).SetAttributes(attr)
	}
}

// SetStructSpanAttributes sets span attributes for all fields of a struct.
func (o *TracerModule) SetStructSpanAttributes(span *trace.Span, prefix string, data interface{}) {
	v := reflect.ValueOf(data)
	if v.Kind() == reflect.Ptr {
		v = v.Elem()
	}
	o.setAttributes(span, prefix, v)
}

func (o *TracerModule) Close() {
	if o.tracerProvider == nil {
		return
	}

	if err := o.tracerProvider.Shutdown(context.Background()); err != nil {
		log.Error().Msgf("Error shutting down OpenTelemetry: %v", err)
	} else {
		log.Info().Msg("OpenTelemetry shutdown successfully")
	}
}
