package use_cases

// ActivateResponse contains provider configuration for agent
type ActivateResponse struct {
	InterfaceID         int
	ProviderName        string
	Endpoint            string
	PublicKey           string
	PresharedKey        *string `json:"-"` // secret: never in an HTTP response
	AllowedIPs          string
	PersistentKeepalive int
}
