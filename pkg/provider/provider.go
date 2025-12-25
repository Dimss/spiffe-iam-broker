package provider

type Credential interface {
	ToJSON() ([]byte, error)
	IsValid() bool
	GetType() string // "aws", "gcp", "azure", etc.
}

type Provider interface {
	// GetCredentials fetch provider credentials
	GetCredentials() (Credential, error)
}
