import axios from 'axios';
import { APIConfig, CreateAPIConfigRequest, UpdateAPIConfigRequest, RateLimitStats } from '../types/api';

const API_BASE_URL = process.env.REACT_APP_API_URL || 'http://localhost:8080';

const api = axios.create({
  baseURL: API_BASE_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const apiService = {
  // API Configuration endpoints
  getAPIConfigs: async (): Promise<APIConfig[]> => {
    const response = await api.get('/api/configs');
    return response.data || [];
  },

  getAPIConfig: async (id: string): Promise<APIConfig> => {
    const response = await api.get(`/api/configs/${id}`);
    return response.data;
  },

  createAPIConfig: async (config: CreateAPIConfigRequest): Promise<APIConfig> => {
    const response = await api.post('/api/configs', config);
    return response.data;
  },

  updateAPIConfig: async (id: string, config: UpdateAPIConfigRequest): Promise<APIConfig> => {
    const response = await api.put(`/api/configs/${id}`, config);
    return response.data;
  },

  deleteAPIConfig: async (id: string): Promise<void> => {
    await api.delete(`/api/configs/${id}`);
  },

  // Statistics endpoints
  getStats: async (apiId?: string): Promise<RateLimitStats | Record<string, RateLimitStats>> => {
    const url = apiId ? `/api/stats?apiId=${apiId}` : '/api/stats';
    const response = await api.get(url);
    return response.data || {};
  },

  // Health check
  healthCheck: async (): Promise<{ status: string; timestamp: string; service: string }> => {
    const response = await api.get('/health');
    return response.data;
  },
};
