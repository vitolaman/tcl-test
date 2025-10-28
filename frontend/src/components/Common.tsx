import React from 'react';

interface LoadingSpinnerProps {
  size?: 'sm' | 'md' | 'lg';
  className?: string;
}

export function LoadingSpinner({ size = 'md', className = '' }: LoadingSpinnerProps) {
  const sizeClasses = {
    sm: 'w-4 h-4',
    md: 'w-6 h-6', 
    lg: 'w-8 h-8'
  };

  return (
    <div 
      className={`loading-spinner ${sizeClasses[size]} ${className}`}
      role="status"
      aria-label="Loading"
    />
  );
}

interface ErrorMessageProps {
  message: string;
  details?: string;
  className?: string;
}

export function ErrorMessage({ message, details, className = '' }: ErrorMessageProps) {
  return (
    <div className={`alert alert-error ${className}`}>
      <div>
        <strong>Error:</strong> {message}
      </div>
      {details && (
        <div className="text-gray-700 mt-2">
          {details}
        </div>
      )}
    </div>
  );
}

interface SuccessMessageProps {
  message: string;
  className?: string;
}

export function SuccessMessage({ message, className = '' }: SuccessMessageProps) {
  return (
    <div className={`alert alert-success ${className}`}>
      {message}
    </div>
  );
}

interface StatusBadgeProps {
  status: string;
  className?: string;
}

export function StatusBadge({ status, className = '' }: StatusBadgeProps) {
  const getStatusClass = (status: string) => {
    switch (status.toUpperCase()) {
      case 'REQUESTED':
        return 'status-requested';
      case 'ACCEPTED':
        return 'status-accepted';
      case 'COMPLETED':
        return 'status-completed';
      case 'REJECTED':
        return 'status-rejected';
      case 'NORMAL':
        return 'status-normal';
      case 'WARNING':
        return 'status-warning';
      case 'CRITICAL':
        return 'status-critical';
      default:
        return 'status-requested';
    }
  };

  return (
    <span className={`status-badge ${getStatusClass(status)} ${className}`}>
      {status}
    </span>
  );
}