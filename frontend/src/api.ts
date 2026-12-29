export interface Campaign {
  id: string;
  name: string;
  advertiser_id: string;
  total_budget_micros: number;
  remaining_budget_micros: number;
  max_bid_micros: number;
  status: 'active' | 'paused' | 'exhausted';
  created_at: string;
  updated_at: string;
}

export interface Bid {
  id: string;
  auction_id: string;
  campaign_id: string;
  amount_micros: number;
  status: 'accepted' | 'won' | 'lost' | 'rejected';
  reason?: string;
  created_at: string;
}

export interface Auction {
  id: string;
  slot_id: string;
  floor_price_micros: number;
  winning_bid_id?: string;
  winning_campaign_id?: string;
  winning_amount_micros: number;
  bid_count: number;
  status: 'completed' | 'no_winner';
  bids?: Bid[];
  created_at: string;
}

export interface OverviewAnalytics {
  total_campaigns: number;
  active_campaigns: number;
  total_auctions: number;
  completed_auctions: number;
  total_bids: number;
  total_spend_micros: number;
  average_winning_bid_micros: number;
}

export interface ReadinessStatus {
  ready: boolean;
  checks: Record<string, string>;
  timestamp: string;
}

export function formatMicros(micros: number): string {
  return `$${(micros / 1_000_000).toFixed(2)}`;
}

async function request<T>(path: string, options: RequestInit = {}): Promise<T> {
  const res = await fetch(path, {
    ...options,
    headers: {
      'Content-Type': 'application/json',
      ...(options.headers || {}),
    },
  });
  if (res.status === 204) {
    return undefined as T;
  }
  const data = await res.json();
  if (!res.ok) {
    throw new Error(data?.error?.message || `Request failed (${res.status})`);
  }
  return data as T;
}

export const api = {
  login: (username: string, password: string) =>
    request<{ access_token: string; expires_at: string }>('/api/v1/auth/login', {
      method: 'POST',
      body: JSON.stringify({ username, password }),
    }),

  getOverview: () => request<OverviewAnalytics>('/api/v1/analytics/overview'),
  getReadiness: () => request<ReadinessStatus>('/readyz'),
  listCampaigns: () => request<{ campaigns: Campaign[] }>('/api/v1/campaigns'),
  listAuctions: () => request<{ auctions: Auction[] }>('/api/v1/auctions'),

  createCampaign: (
    token: string,
    payload: { name: string; advertiser_id: string; total_budget_micros: number; max_bid_micros: number }
  ) =>
    request<Campaign>('/api/v1/campaigns', {
      method: 'POST',
      headers: { Authorization: `Bearer ${token}` },
      body: JSON.stringify(payload),
    }),

  deleteCampaign: (token: string, id: string) =>
    request<void>(`/api/v1/campaigns/${id}`, {
      method: 'DELETE',
      headers: { Authorization: `Bearer ${token}` },
    }),

  executeAuction: (
    payload: { slot_id: string; floor_price_micros: number; bids: { campaign_id: string; amount_micros: number }[] },
    idempotencyKey?: string
  ) =>
    request<Auction>('/api/v1/auctions/execute', {
      method: 'POST',
      headers: idempotencyKey ? { 'Idempotency-Key': idempotencyKey } : {},
      body: JSON.stringify(payload),
    }),
};
