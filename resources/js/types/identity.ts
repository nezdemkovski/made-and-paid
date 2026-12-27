export const UserEventKind = {
  APICredentialCreated: "api_credential_created",
  APICredentialRevoked: "api_credential_revoked",
  APITokenCreated: "api_token_created",
  APITokenRevoked: "api_token_revoked",
  MCPAppConnected: "mcp_app_connected",
  MCPAppDisconnected: "mcp_app_disconnected",
  UserCreated: "user_created",
  MonthlySummaryOn: "monthly_summary_on",
  MonthlySummaryOff: "monthly_summary_off",
  SignedIn: "signed_in",
  EmailChanged: "email_changed",
  PasswordChanged: "password_changed",
  PasswordReset: "password_reset",
  TwoFactorEnabled: "two_factor_enabled",
  TwoFactorDisabled: "two_factor_disabled",
} as const;
export type UserEventKind = (typeof UserEventKind)[keyof typeof UserEventKind];
