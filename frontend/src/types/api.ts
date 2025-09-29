export interface APIConfig {
  id: string;
  name: string;
  baseUrl: string;
  ratePerSec: number;
  ratePerMin: number;
  createdAt: string;
  updatedAt: string;
}

export interface RateLimitStats {
  apiId: string;
  lastRequest: string;
  requestsInQueue: number;
  averageInterval: number;
  currentRate: number;
  isThrottled: boolean;
}

export interface CreateAPIConfigRequest {
  name: string;
  baseUrl: string;
  ratePerSec?: number;
  ratePerMin?: number;
}

export interface UpdateAPIConfigRequest {
  name?: string;
  baseUrl?: string;
  ratePerSec?: number;
  ratePerMin?: number;
}
