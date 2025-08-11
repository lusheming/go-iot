package ports

import "context"

type DeviceShadow struct {
	DeviceID string
	Reported map[string]any
	Desired  map[string]any
	Version  int64
}

type DeviceShadowStore interface {
	Get(ctx context.Context, deviceID string) (DeviceShadow, error)
	UpdateReported(ctx context.Context, deviceID string, reported map[string]any) (DeviceShadow, error)
	UpdateDesired(ctx context.Context, deviceID string, desired map[string]any) (DeviceShadow, error)
}
