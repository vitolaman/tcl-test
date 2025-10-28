import React, { useState } from 'react';
import { CreateTransferRequest, CreateTransferResponse, ApiError } from '../types';
import { useApi } from '../hooks/useApi';
import { LOCATIONS, generateIdempotencyKey } from '../utils/constants';
import { LoadingSpinner, ErrorMessage, SuccessMessage } from './Common';

interface CreateTransferProps {
  onTransferCreated?: (transfer: CreateTransferResponse) => void;
}

export function CreateTransfer({ onTransferCreated }: CreateTransferProps) {
  const [formData, setFormData] = useState<CreateTransferRequest>({
    pallet_id: '',
    from_location: '',
    to_location: ''
  });
  const [isSubmitting, setIsSubmitting] = useState(false);
  const [error, setError] = useState<ApiError | null>(null);
  const [success, setSuccess] = useState<string | null>(null);

  const { post } = useApi<CreateTransferResponse>();

  const handleInputChange = (field: keyof CreateTransferRequest, value: string) => {
    setFormData(prev => ({
      ...prev,
      [field]: value
    }));
    // Clear errors when user starts typing
    if (error) setError(null);
    if (success) setSuccess(null);
  };

  const validateForm = (): string | null => {
    if (!formData.pallet_id.trim()) {
      return 'Pallet ID is required';
    }
    if (!formData.from_location) {
      return 'From location is required';
    }
    if (!formData.to_location) {
      return 'To location is required';
    }
    if (formData.from_location === formData.to_location) {
      return 'From and To locations must be different';
    }
    return null;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    const validationError = validateForm();
    if (validationError) {
      setError({ error: 'VALIDATION_ERROR', message: validationError });
      return;
    }

    setIsSubmitting(true);
    setError(null);
    setSuccess(null);

    try {
      const idempotencyKey = generateIdempotencyKey();
      const response = await post('/transfers', formData, idempotencyKey);
      
      if (response.error) {
        setError(response.error);
      } else if (response.data) {
        setSuccess(`Transfer ${response.data.transfer_id} created successfully!`);
        
        // Reset form
        setFormData({
          pallet_id: '',
          from_location: '',
          to_location: ''
        });
        
        // Notify parent component
        if (onTransferCreated) {
          onTransferCreated(response.data);
        }
      }
    } catch (err) {
      setError({ 
        error: 'UNKNOWN_ERROR', 
        message: 'An unexpected error occurred' 
      });
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <div className="card">
      <div className="card-header">
        <h2 className="card-title">Create Transfer Request</h2>
      </div>

      {error && (
        <ErrorMessage 
          message={error.message} 
          details={error.details ? JSON.stringify(error.details, null, 2) : undefined}
        />
      )}

      {success && (
        <SuccessMessage message={success} />
      )}

      <form onSubmit={handleSubmit} className="form">
        <div className="form-group">
          <label htmlFor="pallet_id" className="form-label">
            Pallet ID *
          </label>
          <input
            id="pallet_id"
            type="text"
            value={formData.pallet_id}
            onChange={(e) => handleInputChange('pallet_id', e.target.value)}
            className={`form-input ${error?.error === 'VALIDATION_ERROR' && !formData.pallet_id ? 'error' : ''}`}
            placeholder="e.g., PLT-12345"
            disabled={isSubmitting}
          />
        </div>

        <div className="form-group">
          <label htmlFor="from_location" className="form-label">
            From Location *
          </label>
          <select
            id="from_location"
            value={formData.from_location}
            onChange={(e) => handleInputChange('from_location', e.target.value)}
            className={`form-select ${error?.error === 'VALIDATION_ERROR' && !formData.from_location ? 'error' : ''}`}
            disabled={isSubmitting}
          >
            <option value="">Select source location</option>
            {LOCATIONS.map(location => (
              <option key={location} value={location}>
                {location}
              </option>
            ))}
          </select>
        </div>

        <div className="form-group">
          <label htmlFor="to_location" className="form-label">
            To Location *
          </label>
          <select
            id="to_location"
            value={formData.to_location}
            onChange={(e) => handleInputChange('to_location', e.target.value)}
            className={`form-select ${error?.error === 'VALIDATION_ERROR' && !formData.to_location ? 'error' : ''}`}
            disabled={isSubmitting}
          >
            <option value="">Select destination location</option>
            {LOCATIONS.filter(location => location !== formData.from_location).map(location => (
              <option key={location} value={location}>
                {location}
              </option>
            ))}
          </select>
        </div>

        <button
          type="submit"
          disabled={isSubmitting}
          className="btn btn-primary"
        >
          {isSubmitting && <LoadingSpinner size="sm" />}
          {isSubmitting ? 'Creating Transfer...' : 'Create Transfer'}
        </button>
      </form>
    </div>
  );
}