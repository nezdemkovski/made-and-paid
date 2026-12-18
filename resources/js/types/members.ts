import type { Role, Section } from "@/types/shared";

export interface Member {
  id: number;
  user_id: number | null;
  email: string;
  name: string | null;
  role: Role;
  sections: Section[];
  pending: boolean;
  two_factor_enabled: boolean;
  invited_at: string;
  accepted_at: string | null;
}

export interface SentInvitation {
  token: string;
  url: string;
  emailed: boolean;
}

export interface Invitation {
  email: string;
  account_name: string;
  has_login: boolean;
}
