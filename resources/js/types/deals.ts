export const DealStatus = {
  Open: "open",
  Won: "won",
  Lost: "lost",
} as const;
export type DealStatus = (typeof DealStatus)[keyof typeof DealStatus];
export const DealEventKind = {
  StageChanged: "stage_changed",
  StepDone: "step_done",
  Won: "won",
  Lost: "lost",
  Reopened: "reopened",
} as const;
export type DealEventKind = (typeof DealEventKind)[keyof typeof DealEventKind];

export interface DealStage {
  id: number;
  deal_flow_id: number;
  name: string;
  position: number;
  in_use: boolean;
}

export interface DealFlow {
  id: number;
  name: string;
  stages: DealStage[];
  deal_count: number;
}

export interface Deal {
  id: number;
  contact_id: number;
  deal_flow_id: number;
  deal_stage_id: number;
  owner_id: number | null;
  name: string;
  amount: string | null;
  currency: string;
  exchange_rate: string;
  amount_local: string | null;
  start_date: string;
  status: DealStatus;
  closed_on: string | null;
  created_at: string;
}

export interface DealStep {
  id: number;
  deal_id: number;
  assignee_id: number | null;
  assignee_name: string | null;
  name: string;
  due_on: string;
  completed_on: string | null;
  overdue: boolean;
  due_today: boolean;
}

export interface DealListItem extends Deal {
  contact_name: string;
  stage_name: string;
  next_step: DealStep | null;
}

export interface DealUser {
  id: number;
  name: string;
}

export interface DealHistoryItem {
  id: number;
  type: DealHistoryType;
  kind: DealEventKind | null;
  text: string | null;
  created_at: string;
}

export interface DealEstimate {
  id: number;
  number: string | null;
  issued_on: string;
  status: string;
  subtotal: string;
  currency: string;
}

export interface DealDetail extends DealListItem {
  local_currency: string;
  owner_name: string | null;
  assignees: DealUser[];
  default_assignee_id: number;
  actions: { new_estimate: boolean; close: boolean; reopen: boolean; edit: boolean };
  flow: DealFlow;
  next_steps: DealStep[];
  history: DealHistoryItem[];
  estimates: DealEstimate[];
}

export interface DealBoardColumn {
  stage_id: number;
  name: string;
  deals: DealListItem[];
  total: string;
}

export interface DealBoard {
  flows: DealFlow[];
  flow_id: number | null;
  columns: DealBoardColumn[];
}

export interface DealNextStepItem {
  id: number;
  name: string;
  due_on: string;
  overdue: boolean;
  due_today: boolean;
  deal_id: number;
  deal_name: string;
  contact_name: string;
}

export interface DealPrefill {
  contact_id: number | null;
  name: string;
  deal_flow_id: number | null;
  amount: string | null;
  currency: string;
  exchange_rate: string;
  start_date: string;
  local_currency: string;
}

export interface DealFlowPrefill {
  name: string;
  number: number;
}

export const DealHistoryType = {
  Note: "note",
  Event: "event",
} as const;
export type DealHistoryType = (typeof DealHistoryType)[keyof typeof DealHistoryType];
