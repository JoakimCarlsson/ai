module github.com/joakimcarlsson/ai/tests

go 1.26.0

require (
	github.com/joakimcarlsson/ai/agent v0.5.11
	github.com/joakimcarlsson/ai/fim v0.3.3
	github.com/joakimcarlsson/ai/llm v0.8.3
	github.com/joakimcarlsson/ai/memory v0.2.17
	github.com/joakimcarlsson/ai/message v0.7.1
	github.com/joakimcarlsson/ai/prompt v0.1.1
	github.com/joakimcarlsson/ai/schema v0.2.2
	github.com/joakimcarlsson/ai/session v0.1.10
	github.com/joakimcarlsson/ai/stt v0.3.3
	github.com/joakimcarlsson/ai/tokens v0.2.13
	github.com/joakimcarlsson/ai/tokens/summarize v0.1.19
	github.com/joakimcarlsson/ai/tool v0.1.6
	github.com/joakimcarlsson/ai/tracing v0.2.4
	github.com/joakimcarlsson/ai/tts v0.4.0
	github.com/joakimcarlsson/ai/types v0.2.1
	github.com/joakimcarlsson/ai/voice v0.2.18
	go.opentelemetry.io/otel v1.47.0
	go.opentelemetry.io/otel/sdk v1.47.0
	go.opentelemetry.io/otel/sdk/log v1.47.0
	go.opentelemetry.io/otel/sdk/metric v1.47.0
)

require (
	github.com/cenkalti/backoff/v5 v5.0.3 // indirect
	github.com/cespare/xxhash/v2 v2.3.0 // indirect
	github.com/go-logr/logr v1.4.4 // indirect
	github.com/go-logr/stdr v1.2.2 // indirect
	github.com/google/jsonschema-go v0.4.3 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/grpc-ecosystem/grpc-gateway/v2 v2.33.0 // indirect
	github.com/joakimcarlsson/ai/embeddings v0.3.3 // indirect
	github.com/modelcontextprotocol/go-sdk v1.8.0 // indirect
	github.com/segmentio/asm v1.2.1 // indirect
	github.com/segmentio/encoding v0.5.4 // indirect
	github.com/yosida95/uritemplate/v3 v3.0.2 // indirect
	go.opentelemetry.io/auto/sdk v1.2.2 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlplog/otlploghttp v0.23.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp v1.47.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace v1.47.0 // indirect
	go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp v1.47.0 // indirect
	go.opentelemetry.io/otel/log v1.47.0 // indirect
	go.opentelemetry.io/otel/metric v1.47.0 // indirect
	go.opentelemetry.io/otel/trace v1.47.0 // indirect
	go.opentelemetry.io/proto/otlp v1.11.1 // indirect
	go.yaml.in/yaml/v3 v3.0.6 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/oauth2 v0.38.0 // indirect
	golang.org/x/sync v0.25.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
	golang.org/x/time v0.16.0 // indirect
	google.golang.org/genproto/googleapis/api v0.0.0-20261123191846-1e707ab9fbc2 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20261123191846-1e707ab9fbc2 // indirect
	google.golang.org/grpc v1.85.0 // indirect
	google.golang.org/protobuf v1.36.12 // indirect
)

replace (
	github.com/joakimcarlsson/ai/agent => ../agent
	github.com/joakimcarlsson/ai/embeddings => ../embeddings
	github.com/joakimcarlsson/ai/fim => ../fim
	github.com/joakimcarlsson/ai/llm => ../llm
	github.com/joakimcarlsson/ai/memory => ../memory
	github.com/joakimcarlsson/ai/message => ../message
	github.com/joakimcarlsson/ai/prompt => ../prompt
	github.com/joakimcarlsson/ai/schema => ../schema
	github.com/joakimcarlsson/ai/session => ../session
	github.com/joakimcarlsson/ai/stt => ../stt
	github.com/joakimcarlsson/ai/tokens => ../tokens
	github.com/joakimcarlsson/ai/tool => ../tool
	github.com/joakimcarlsson/ai/tracing => ../tracing
	github.com/joakimcarlsson/ai/tts => ../tts
	github.com/joakimcarlsson/ai/types => ../types
	github.com/joakimcarlsson/ai/voice => ../voice
)
