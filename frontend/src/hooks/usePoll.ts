import { useState, useEffect, useCallback } from 'react';
import { Transfer } from '../types';

interface UsePollOptions {
  interval?: number;
  enabled?: boolean;
}

export function usePoll<T>(
  fetchFunction: () => Promise<T>,
  options: UsePollOptions = {}
) {
  const { interval = 5000, enabled = true } = options;
  const [data, setData] = useState<T | undefined>(undefined);
  const [error, setError] = useState<Error | undefined>(undefined);
  const [loading, setLoading] = useState<boolean>(false);

  const fetchData = useCallback(async () => {
    if (!enabled) return;
    
    try {
      setLoading(true);
      const result = await fetchFunction();
      setData(result);
      setError(undefined);
    } catch (err) {
      setError(err instanceof Error ? err : new Error('Unknown error'));
    } finally {
      setLoading(false);
    }
  }, [fetchFunction, enabled]);

  useEffect(() => {
    if (!enabled) return;

    fetchData(); // Initial fetch
    
    const intervalId = setInterval(fetchData, interval);
    
    return () => clearInterval(intervalId);
  }, [fetchData, interval, enabled]);

  return {
    data,
    error,
    loading,
    refetch: fetchData
  };
}

// Hook specifically for polling transfer status
export function useTransferPolling(transferId: string | undefined, enabled: boolean = true) {
  const fetchTransfer = useCallback(async (): Promise<Transfer> => {
    if (!transferId) throw new Error('Transfer ID is required');
    
    const response = await fetch(`http://localhost:8080/transfers/${transferId}`, {
      headers: {
        'Authorization': 'Bearer operator-token'
      }
    });
    
    if (!response.ok) {
      throw new Error(`Failed to fetch transfer: ${response.statusText}`);
    }
    
    return response.json();
  }, [transferId]);

  return usePoll(fetchTransfer, { 
    interval: 5000, 
    enabled: enabled && !!transferId 
  });
}