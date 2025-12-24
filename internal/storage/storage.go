package storage

import "context"

type Storage interface {
	Upload(ctx context.Context, objectName string, data []byte) error
}