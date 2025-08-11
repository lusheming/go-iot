package domain

type Device struct {
	ID        string
	TenantID  string
	ProductID string
	Tags      map[string]string
}

type Command struct {
	CommandID string
	DeviceID  string
	Name      string
	Params    map[string]any
	TTL       int64
}
