package models

type MCPSessionKind string

const (
	MCPSessionCode    MCPSessionKind = "code"
	MCPSessionPKCE    MCPSessionKind = "pkce"
	MCPSessionAccess  MCPSessionKind = "access"
	MCPSessionRefresh MCPSessionKind = "refresh"
)
