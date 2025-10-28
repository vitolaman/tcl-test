export interface Transfer {
  transfer_id: string;
  status: 'REQUESTED' | 'ACCEPTED' | 'COMPLETED' | 'REJECTED';
  pallet_id: string;
  from_location: string;
  to_location: string;
  requested_by: string;
  requested_at: string;
  approved_by?: string;
  approved_at?: string;
  completed_by?: string;
  completed_at?: string;
  timeline?: TimelineEntry[];
}

export interface TimelineEntry {
  status: string;
  timestamp: string;
  actor: string;
}

export interface CreateTransferRequest {
  pallet_id: string;
  from_location: string;
  to_location: string;
}

export interface CreateTransferResponse {
  transfer_id: string;
  status: string;
  pallet_id: string;
  from_location: string;
  to_location: string;
  requested_by: string;
  requested_at: string;
}

export interface TemperatureAlert {
  id: string;
  room_id: string;
  room_name: string;
  current_temperature: number;
  min_threshold: number;
  max_threshold: number;
  status: 'NORMAL' | 'WARNING' | 'CRITICAL';
  timestamp: string;
  duration_minutes?: number;
}

export interface ApiError {
  error: string;
  message: string;
  details?: any;
}

export interface User {
  email: string;
  role: 'operator' | 'supervisor';
}

export interface ApiResponse<T> {
  data?: T;
  error?: ApiError;
  loading: boolean;
}

export interface TransferListResponse {
  pagination: {
    count: number;
    limit: number;
    offset: number;
  };
  transfer_ids: string[];
}

export interface TransferListParams {
  limit?: number;
  offset?: number;
}