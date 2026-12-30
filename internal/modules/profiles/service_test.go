package profiles

import (
	"context"
	"errors"
	"testing"
)

func TestProfileOperationsRequireEncryption(t *testing.T) {
	service := NewService(nil, nil, "sqlite")
	if _, err := service.List(context.Background(), "user-1"); !errors.Is(err, ErrEncryptionUnavailable) {
		t.Fatalf("expected encryption unavailable, got %v", err)
	}
	if _, err := service.Create(context.Background(), Actor{}, "名称", "self", "unspecified", "", BirthInfoPayload{}); !errors.Is(err, ErrEncryptionUnavailable) {
		t.Fatalf("expected encryption unavailable, got %v", err)
	}
}
