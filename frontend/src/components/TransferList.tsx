import React, { useState, useEffect, useCallback } from 'react';
import { useNavigate } from 'react-router-dom';
import { TransferListResponse, TransferListParams } from '../types';
import { useApi } from '../hooks/useApi';
import { LoadingSpinner, ErrorMessage } from './Common';

interface TransferListProps {
  initialLimit?: number;
  showPagination?: boolean;
  title?: string;
}

export function TransferList({ 
  initialLimit = 10, 
  showPagination = true,
  title = "Recent Transfers"
}: TransferListProps) {
  const [params, setParams] = useState<TransferListParams>({
    limit: initialLimit,
    offset: 0
  });
  const [transferIds, setTransferIds] = useState<string[]>([]);
  const [pagination, setPagination] = useState({
    count: 0,
    limit: initialLimit,
    offset: 0
  });
  
  const { get, loading, error } = useApi<TransferListResponse>();
  const navigate = useNavigate();

  const fetchTransfers = useCallback(async () => {
    const queryParams = new URLSearchParams();
    if (params.limit) queryParams.append('limit', params.limit.toString());
    if (params.offset) queryParams.append('offset', params.offset.toString());
    
    const response = await get(`/transfers?${queryParams.toString()}`);
    
    if (response.data) {
      setTransferIds(response.data.transfer_ids);
      setPagination(response.data.pagination);
    }
  }, [get, params]);

  useEffect(() => {
    fetchTransfers();
  }, [fetchTransfers]);

  const handleTransferClick = (transferId: string) => {
    navigate(`/transfers/${transferId}`);
  };

  const handlePageChange = (newOffset: number) => {
    setParams(prev => ({ ...prev, offset: newOffset }));
  };

  const currentPage = Math.floor((params.offset || 0) / (params.limit || initialLimit)) + 1;
  const totalPages = Math.ceil(pagination.count / (params.limit || initialLimit));
  const hasNextPage = (params.offset || 0) + (params.limit || initialLimit) < pagination.count;
  const hasPrevPage = (params.offset || 0) > 0;

  if (loading && transferIds.length === 0) {
    return (
      <div className="card">
        <div className="card-header">
          <h3 className="card-title">{title}</h3>
        </div>
        <div className="text-center py-8">
          <LoadingSpinner size="lg" />
          <p className="mt-4 text-gray-500">Loading transfers...</p>
        </div>
      </div>
    );
  }

  return (
    <div className="card">
      <div className="card-header">
        <div className="flex justify-between items-center">
          <h3 className="card-title">{title}</h3>
          {loading && (
            <div className="flex items-center gap-2 text-gray-500 text-sm">
              <LoadingSpinner size="sm" />
              Refreshing...
            </div>
          )}
        </div>
        {pagination.count > 0 && (
          <p className="text-gray-500 text-sm mt-1">
            Showing {Math.min((params.offset || 0) + 1, pagination.count)}-{Math.min((params.offset || 0) + (params.limit || initialLimit), pagination.count)} of {pagination.count} transfers
          </p>
        )}
      </div>

      {error && (
        <ErrorMessage message={error.message} />
      )}

      {transferIds.length === 0 && !loading ? (
        <div className="text-center py-8 text-gray-500">
          <p>No transfers found.</p>
        </div>
      ) : (
        <>
          <div className="overflow-x-auto">
            <table className="table">
              <thead>
                <tr>
                  <th>Transfer ID</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {transferIds.map(transferId => (
                  <tr key={transferId} className="hover:bg-gray-50">
                    <td>
                      <code className="text-sm font-mono bg-gray-100 px-2 py-1 rounded">
                        {transferId}
                      </code>
                    </td>
                    <td>
                      <button
                        onClick={() => handleTransferClick(transferId)}
                        className="btn btn-primary py-1 px-3 text-sm"
                      >
                        View Details
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>

          {showPagination && totalPages > 1 && (
            <div className="mt-6 pt-4 border-t border-gray-200">
              <div className="flex items-center justify-between">
                <div className="text-sm text-gray-700">
                  Page {currentPage} of {totalPages}
                </div>
                
                <div className="flex gap-2">
                  <button
                    onClick={() => handlePageChange(Math.max(0, (params.offset || 0) - (params.limit || initialLimit)))}
                    disabled={!hasPrevPage || loading}
                    className="btn btn-secondary py-1 px-3 text-sm"
                  >
                    Previous
                  </button>
                  
                  <button
                    onClick={() => handlePageChange((params.offset || 0) + (params.limit || initialLimit))}
                    disabled={!hasNextPage || loading}
                    className="btn btn-secondary py-1 px-3 text-sm"
                  >
                    Next
                  </button>
                </div>
              </div>
            </div>
          )}
        </>
      )}

      {/* Refresh button */}
      <div className="mt-4 text-center">
        <button
          onClick={fetchTransfers}
          disabled={loading}
          className="btn btn-secondary py-1 px-4 text-sm"
        >
          {loading && <LoadingSpinner size="sm" />}
          {loading ? 'Refreshing...' : 'Refresh'}
        </button>
      </div>
    </div>
  );
}