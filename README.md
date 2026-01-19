# gwc-trace

`gwc-trace` is a lightweight, dependency-free Go module for generating and propagating trace IDs through `context.Context`.

## Features

- **UUID-based:** Generates standard v4 UUIDs for tracing.
- **Context Propagation:** Provides simple functions to set and get trace IDs from a standard `context.Context`.
- **Zero Dependencies:** A pure library that can be used in any Go application (web, CLI, workers, etc.).

## Installation

```bash
go get github.com/yannick2025-tech/gwc-trace
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"github.com/yannick2025-tech/gwc-trace"
)

// A function that does some work and accepts a context
func doWork(ctx context.Context) {
	// Retrieve the trace ID from the context
	traceID := trace.FromContext(ctx)
	fmt.Printf("Doing work with trace ID: %s\n", traceID)
}

func main() {
	// 1. Create a new trace ID at the beginning of an operation (e.g., an incoming request)
	traceID := trace.New()
	fmt.Printf("Generated new trace ID: %s\n", traceID)

	// 2. Inject the trace ID into a context
	ctx := context.Background()
	ctxWithTrace := trace.WithContext(ctx, traceID)

	// 3. Pass the context to other functions
	doWork(ctxWithTrace)
}
```

## License

This project is licensed under the Apache 2.0 License. See the [LICENSE](LICENSE) file for details.

```