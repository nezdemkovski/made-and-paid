export interface PendingTransfer {
  id: number;
  email: string;
  expires_at: string;
  owner_confirmed: boolean;
  new_owner_confirmed: boolean;
}

export const TransferSide = {
  Owner: "owner",
  NewOwner: "new_owner",
} as const;
export type TransferSide = (typeof TransferSide)[keyof typeof TransferSide];

export interface TransferView extends PendingTransfer {
  account_name: string;
  side: TransferSide;
  completed: boolean;
  needs_login: boolean;
  sign_out_first: boolean;
}

export interface TransferLinks {
  owner_url: string;
  new_owner_url: string;
}
