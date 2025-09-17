
package logger

import (
	"context"

	"go.uber.org/zap"
)

type Interface interface {
	Debug(ctx context.Context, message string, args ...zap.Field)
	Info(ctx context.Context, message string, args ...zap.Field)
	Warn(ctx context.Context, message string, args ...zap.Field)
	Error(ctx context.Context, message string, args ...zap.Field)
	Fatal(message string, args ...zap.Field)
}
