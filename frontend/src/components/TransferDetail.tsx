import React, { useEffect, useState } from 'react';
import { useParams } from 'react-router-dom';
import { Transfer, User } from '../types';
import { useTransferPolling } from '../hooks/usePoll';
import { useApi } from '../hooks/useApi';
import { formatDateTime } from '../utils/constants';
import { LoadingSpinner, ErrorMessage, StatusBadge } from './Common';

// Mock user - in real app this would come from authentication context
const MOCK_USER: User = {
  email: 'supervisor@example.com',
  role: 'supervisor'
};

interface TransferDetailProps {
  transferId?: string;
}

export function TransferDetail({ transferId: propTransferId }: TransferDetailProps) {
  const { id: paramTransferId } = useParams<{ id: string }>();
  const transferId = propTransferId || paramTransferId;
  
  const [actionLoading, setActionLoading] = useState<string | null>(null);
  const [actionError, setActionError] = useState<string | null>(null);
  
  const { post } = useApi();
  
  // Use polling to get real-time updates
  const { data: transfer, error, loading, refetch } = useTransferPolling(transferId, true);

  const canAccept = transfer?.status === 'REQUESTED' && MOCK_USER.role === 'supervisor';
  const canComplete = transfer?.status === 'ACCEPTED' && MOCK_USER.role === 'supervisor';

  const handleAccept = async () => {
    if (!transferId) return;
    
    setActionLoading('accept');
    setActionError(null);
    
    try {
      const response = await post(`/transfers/${transferId}/accept`, null);
      if (response.error) {
        setActionError(response.error.message);
      } else {
        // Refetch to get updated data
        refetch();
      }
    } catch (err) {
      setActionError('Failed to accept transfer');
    } finally {
      setActionLoading(null);
    }
  };

  const handleComplete = async () => {
    if (!transferId) return;
    
    setActionLoading('complete');
    setActionError(null);
    
    try {
      const response = await post(`/transfers/${transferId}/complete`, {
        completion_time: new Date().toISOString()
      });
      if (response.error) {
        setActionError(response.error.message);
      } else {
        // Refetch to get updated data
        refetch();
      }
    } catch (err) {
      setActionError('Failed to complete transfer');
    } finally {
      setActionLoading(null);
    }
  };

  if (!transferId) {
    return (
      <div className="card">
        <ErrorMessage message="Transfer ID is required" />
      </div>
    );
  }

  if (loading && !transfer) {
    return (
      <div className="card">
        <div className="text-center">
          <LoadingSpinner size="lg" />
          <p className="mt-4 text-gray-500">Loading transfer details...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="card">
        <ErrorMessage message={error.message} />
      </div>
    );
  }

  if (!transfer) {
    return (
      <div className="card">
        <ErrorMessage message="Transfer not found" />
      </div>
    );
  }

  return (
    <div className="grid grid-cols-1 gap-6">
      {/* Transfer Overview */}
      <div className="card">
        <div className="card-header">
          <div className="flex justify-between items-start">
            <div>
              <h2 className="card-title">Transfer Details</h2>
              <p className="text-gray-500">ID: {transfer.transfer_id}</p>
            </div>
            <StatusBadge status={transfer.status} />
          </div>
        </div>

        <div className="grid grid-cols-2 gap-4">
          <div>
            <h3 className="font-semibold text-gray-700 mb-2">Pallet Information</h3>
            <p><strong>Pallet ID:</strong> {transfer.pallet_id}</p>
          </div>
          
          <div>
            <h3 className="font-semibold text-gray-700 mb-2">Movement</h3>
            <p><strong>From:</strong> {transfer.from_location}</p>
            <p><strong>To:</strong> {transfer.to_location}</p>
          </div>

          <div>
            <h3 className="font-semibold text-gray-700 mb-2">Requested By</h3>
            <p>{transfer.requested_by}</p>
            <p className="text-gray-500 text-sm">
              {formatDateTime(transfer.requested_at)}
            </p>
          </div>

          {transfer.approved_by && (
            <div>
              <h3 className="font-semibold text-gray-700 mb-2">Approved By</h3>
              <p>{transfer.approved_by}</p>
              {transfer.approved_at && (
                <p className="text-gray-500 text-sm">
                  {formatDateTime(transfer.approved_at)}
                </p>
              )}
            </div>
          )}

          {transfer.completed_by && (
            <div>
              <h3 className="font-semibold text-gray-700 mb-2">Completed By</h3>
              <p>{transfer.completed_by}</p>
              {transfer.completed_at && (
                <p className="text-gray-500 text-sm">
                  {formatDateTime(transfer.completed_at)}
                </p>
              )}
            </div>
          )}
        </div>

        {/* Action Buttons */}
        {(canAccept || canComplete) && (
          <div className="mt-6 pt-4 border-t border-gray-200">
            <div className="flex gap-3">
              {canAccept && (
                <button
                  onClick={handleAccept}
                  disabled={actionLoading === 'accept'}
                  className="btn btn-primary"
                >
                  {actionLoading === 'accept' && <LoadingSpinner size="sm" />}
                  {actionLoading === 'accept' ? 'Accepting...' : 'Accept Transfer'}
                </button>
              )}
              
              {canComplete && (
                <button
                  onClick={handleComplete}
                  disabled={actionLoading === 'complete'}
                  className="btn btn-success"
                >
                  {actionLoading === 'complete' && <LoadingSpinner size="sm" />}
                  {actionLoading === 'complete' ? 'Completing...' : 'Complete Transfer'}
                </button>
              )}
            </div>
            
            {actionError && (
              <ErrorMessage message={actionError} className="mt-3" />
            )}
          </div>
        )}
      </div>

      {/* Timeline */}
      {transfer.timeline && transfer.timeline.length > 0 && (
        <div className="card">
          <div className="card-header">
            <h3 className="card-title">Transfer Timeline</h3>
          </div>
          
          <div className="timeline">
            {transfer.timeline.map((entry, index) => (
              <div key={index} className={`timeline-item ${entry.status === 'COMPLETED' ? 'completed' : ''}`}>
                <div className="timeline-content">
                  <div className="flex justify-between items-start">
                    <div>
                      <StatusBadge status={entry.status} />
                      <p className="text-gray-700 mt-1">By: {entry.actor}</p>
                    </div>
                    <p className="text-gray-500 text-sm">
                      {formatDateTime(entry.timestamp)}
                    </p>
                  </div>
                </div>
              </div>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}