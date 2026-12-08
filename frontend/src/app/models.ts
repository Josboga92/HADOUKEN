export interface Session {
  username: string;
  is_admin: boolean;
}

export interface PublicConfig {
  signup_enabled: boolean;
}

export interface FearGreed {
  value: number;
  classification: string;
  label: string;
  source: string;
  updated_at: string;
}

export type AssetSort = '' | 'gainers' | 'losers' | 'volume';

export interface Asset {
  id: string;
  symbol: string;
  name: string;
  image: string;
  rank: number;
  price: number;
  market_cap: number;
  volume_24h: number;
  high_24h: number;
  low_24h: number;
  change_1h: number;
  change_24h: number;
  change_7d: number;
  last_updated: string;
  recorded_at: string;
  sparkline_7d: number[];
}

export interface FXRate {
  base: string;
  currency: string;
  rate: number;
  rate_date: string;
  updated_at: string;
}

export interface SyncStatus {
  coingecko_configured: boolean;
  market_last_attempt?: string;
  market_last_success?: string;
  market_error?: string;
  market_assets: number;
  market_complete: boolean;
  market_source?: string;
  fx_last_success?: string;
  fx_error?: string;
  fear_greed?: FearGreed;
  refresh_seconds: number;
}

export interface Dashboard {
  summary: {
    assets: number;
    market_cap: number;
    volume_24h: number;
    btc_dominance: number;
    eth_dominance: number;
    updated_at: string;
  };
  fx: FXRate[];
  sync: SyncStatus;
}

export interface PaginatedAssets {
  items: Asset[];
  total: number;
  page: number;
  page_size: number;
}

export interface HistoryPoint {
  at: string;
  price: number;
}

export interface EventItem {
  id: number;
  level: string;
  type: string;
  message: string;
  created_at: string;
}

export interface EventList {
  items: EventItem[];
}

export interface History {
  items: HistoryPoint[];
  hours: number;
}

export interface FavoriteList {
  items: string[];
}
