import { useState, useCallback } from 'react';
import { ApiResponse, ApiError } from '../types';

const API_BASE_URL = (window as any).env?.REACT_APP_API_URL || 'http://localhost:8080';

// Mock JWT token - in real app this would come from authentication
const MOCK_TOKEN = 'supervisor-token';

export function useApi<T>() {
  const [data, setData] = useState<T | undefined>(undefined);
  const [error, setError] = useState<ApiError | undefined>(undefined);
  const [loading, setLoading] = useState<boolean>(false);

  const request = useCallback(async (
    url: string, 
    options: RequestInit = {},
    idempotencyKey?: string
  ): Promise<ApiResponse<T>> => {
    setLoading(true);
    setError(undefined);

    try {
      const headers: Record<string, string> = {
        'Content-Type': 'application/json',
        'Authorization': `Bearer ${MOCK_TOKEN}`,
        ...(options.headers as Record<string, string>),
      };

      if (idempotencyKey) {
        headers['Idempotency-Key'] = idempotencyKey;
      }

      const response = await fetch(`${API_BASE_URL}${url}`, {
        ...options,
        headers,
      });

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({ 
          error: 'UNKNOWN_ERROR', 
          message: `HTTP ${response.status}: ${response.statusText}` 
        }));
        setError(errorData);
        return { error: errorData, loading: false };
      }

      const responseData = await response.json();
      setData(responseData);
      return { data: responseData, loading: false };
    } catch (err) {
      const apiError: ApiError = {
        error: 'NETWORK_ERROR',
        message: err instanceof Error ? err.message : 'Network request failed'
      };
      setError(apiError);
      return { error: apiError, loading: false };
    } finally {
      setLoading(false);
    }
  }, []);

  const get = useCallback((url: string) => request(url), [request]);
  
  const post = useCallback((url: string, body: any, idempotencyKey?: string) => 
    request(url, { 
      method: 'POST', 
      body: JSON.stringify(body) 
    }, idempotencyKey), [request]);

  const put = useCallback((url: string, body?: any) => 
    request(url, { 
      method: 'PUT', 
      body: body ? JSON.stringify(body) : undefined 
    }), [request]);

  return {
    data,
    error,
    loading,
    get,
    post,
    put,
    request
  };
}