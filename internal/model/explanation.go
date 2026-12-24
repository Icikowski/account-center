package model

// AccessSource identifies where an access rule was defined.
type AccessSource string

// Predefined access rule sources.
const (
	AccessSourceServiceRole   AccessSource = "service_role"
	AccessSourceGlobalAccess  AccessSource = "global_access"
	AccessSourceGeneralAccess AccessSource = "general_access"
)

// AccessCandidate represents a single access rule considered for a user and service.
type AccessCandidate struct {
	Source  AccessSource
	Group   string
	Role    UserRole
	Matched bool
	Winner  bool
}

// ServiceExplanation describes how the effective access level for a service was determined for a user.
type ServiceExplanation struct {
	Service       Service
	Granted       bool
	EffectiveRole UserRole
	Candidates    []AccessCandidate
}
