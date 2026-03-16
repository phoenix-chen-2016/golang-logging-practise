package main

import (
	"context"
	"io"
	"log/slog"
	"os"

	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutlog"
	"go.opentelemetry.io/otel/exporters/stdout/stdouttrace"
	"go.opentelemetry.io/otel/log/global"
	sdklog "go.opentelemetry.io/otel/sdk/log"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

const serviceName = "otelslog-example"

func setupLoggerProvider() (*sdklog.LoggerProvider, error) {
	exporter, err := stdoutlog.New(stdoutlog.WithPrettyPrint())
	if err != nil {
		return nil, err
	}
	provider := sdklog.NewLoggerProvider(
		sdklog.WithProcessor(sdklog.NewBatchProcessor(exporter)),
	)
	return provider, nil
}

func setupTracerProvider() (*sdktrace.TracerProvider, error) {
	// 僅用來示範 TraceID/SpanID，trace 內容丟棄不印出
	exporter, err := stdouttrace.New(stdouttrace.WithWriter(io.Discard))
	if err != nil {
		return nil, err
	}
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithBatcher(exporter),
	)
	return provider, nil
}

func main() {
	ctx := context.Background()

	// 初始化 LoggerProvider
	logProvider, err := setupLoggerProvider()
	if err != nil {
		slog.Error("初始化 LoggerProvider 失敗", "error", err)
		os.Exit(1)
	}
	defer logProvider.Shutdown(ctx)
	global.SetLoggerProvider(logProvider)

	// 初始化 TracerProvider
	traceProvider, err := setupTracerProvider()
	if err != nil {
		slog.Error("初始化 TracerProvider 失敗", "error", err)
		os.Exit(1)
	}
	defer traceProvider.Shutdown(ctx)
	otel.SetTracerProvider(traceProvider)

	// 建立 slog logger（透過 otelslog bridge）
	logger := otelslog.NewLogger(serviceName)
	slog.SetDefault(logger)

	tracer := otel.Tracer(serviceName)

	// root span：涵蓋整個服務生命週期
	ctx, rootSpan := tracer.Start(ctx, "main")
	defer rootSpan.End()

	slog.InfoContext(ctx, "服務啟動", "service", serviceName)

	// 獨立 root span：從空白 context 建立，不繼承 main span
	checkoutCtx, span := tracer.Start(context.Background(), "handle-checkout")
	slog.InfoContext(checkoutCtx, "進入 handle-checkout span")

	// validate-stock 是 handle-checkout 的子 span
	ctx2, childSpan := tracer.Start(checkoutCtx, "validate-stock")
	slog.InfoContext(ctx2, "驗證庫存中",
		slog.String("sku", "ITEM-007"),
		slog.Int("stock", 3),
	)
	slog.WarnContext(ctx2, "庫存偏低", slog.String("sku", "ITEM-007"))
	childSpan.End()

	slog.InfoContext(checkoutCtx, "handle-checkout 完成",
		slog.Int("status_code", 200),
		slog.Float64("latency_ms", 42.7),
	)
	span.End()

	slog.InfoContext(ctx, "服務正常關閉")
}
