package constants

var (
	// DefaultAllowedPathsWithoutAuth are the default paths that do not require authentication
	DefaultAllowedPathsWithoutAuth = []string{
		"/healthz", 
		"/metrics",
	}
)

const (
	// CorrelationId is the key used to store correlation ID in gin context
	CorrelationId = "correlation_id"
)

