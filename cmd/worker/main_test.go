package main

import (
	"context"
	"testing"

	"mingli.local/platform/internal/modules/tasks"
)

func TestEchoHandler(t *testing.T) {
	result, err := handle(context.Background(), tasks.Task{
		Type:        "system.echo",
		PayloadJSON: `{"message":"hello"}`,
	})
	if err != nil {
		t.Fatalf("handle echo: %v", err)
	}
	value, ok := result.(map[string]any)
	if !ok || value["message"] != "hello" || value["verified"] != true {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestUnknownTaskTypeIsRejected(t *testing.T) {
	if _, err := handle(context.Background(), tasks.Task{Type: "evil.exec", PayloadJSON: `{}`}); err == nil {
		t.Fatal("unsupported task type must not execute")
	}
}

func TestCanceledContextStopsEcho(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := handle(ctx, tasks.Task{Type: "system.echo", PayloadJSON: `{"message":"hello"}`}); err == nil {
		t.Fatal("canceled context must fail the task")
	}
}
