import React, { useState, useEffect } from 'react';
import { TemperatureAlert } from '../types';
import { formatDateTime, getTemperatureStatus, TEMPERATURE_RANGE } from '../utils/constants';
import { LoadingSpinner, ErrorMessage, StatusBadge } from './Common';
import mockAlerts from '../data/mockAlerts.json';

export function TemperatureAlerts() {
  const [alerts, setAlerts] = useState<TemperatureAlert[]>([]);
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [filter, setFilter] = useState<'ALL' | 'NORMAL' | 'WARNING' | 'CRITICAL'>('ALL');

  useEffect(() => {
    // Simulate API call to fetch alerts
    const fetchAlerts = async () => {
      try {
        setLoading(true);
        
        // In a real app, this would be an API call
        // const response = await fetch(`${API_BASE_URL}/alerts`);
        // const data = await response.json();
        
        // For this MVP, we'll use mock data from JSON file
        await new Promise(resolve => setTimeout(resolve, 500)); // Simulate network delay
        
        // Process mock data to ensure status is calculated correctly
        const processedAlerts: TemperatureAlert[] = mockAlerts.map(alert => ({
          ...alert,
          status: getTemperatureStatus(alert.current_temperature)
        }));
        
        setAlerts(processedAlerts);
        setError(null);
      } catch (err) {
        setError('Failed to fetch temperature alerts');
        console.error('Error fetching alerts:', err);
      } finally {
        setLoading(false);
      }
    };

    fetchAlerts();
    
    // Set up auto-refresh every 30 seconds
    const interval = setInterval(fetchAlerts, 30000);
    
    return () => clearInterval(interval);
  }, []);

  const filteredAlerts = alerts.filter(alert => {
    if (filter === 'ALL') return true;
    return alert.status === filter;
  });

  const getTemperatureBadgeColor = (temp: number): string => {
    if (temp >= TEMPERATURE_RANGE.MIN && temp <= TEMPERATURE_RANGE.MAX) {
      return 'text-green-600 bg-green-100';
    } else if (Math.abs(temp - ((TEMPERATURE_RANGE.MIN + TEMPERATURE_RANGE.MAX) / 2)) > 5) {
      return 'text-red-600 bg-red-100';
    } else {
      return 'text-yellow-600 bg-yellow-100';
    }
  };

  if (loading) {
    return (
      <div className="card">
        <div className="text-center">
          <LoadingSpinner size="lg" />
          <p className="mt-4 text-gray-500">Loading temperature alerts...</p>
        </div>
      </div>
    );
  }

  if (error) {
    return (
      <div className="card">
        <ErrorMessage message={error} />
      </div>
    );
  }

  return (
    <div className="card">
      <div className="card-header">
        <div className="flex justify-between items-center">
          <div>
            <h2 className="card-title">Temperature Alerts</h2>
            <p className="text-gray-500 text-sm">
              Normal range: {TEMPERATURE_RANGE.MIN}°C to {TEMPERATURE_RANGE.MAX}°C
            </p>
          </div>
          
          {/* Filter Controls */}
          <div className="flex gap-2">
            {(['ALL', 'NORMAL', 'WARNING', 'CRITICAL'] as const).map(status => (
              <button
                key={status}
                onClick={() => setFilter(status)}
                className={`btn ${filter === status ? 'btn-primary' : 'btn-secondary'} py-1 px-2 text-sm`}
              >
                {status}
                {status !== 'ALL' && (
                  <span className="ml-1">
                    ({alerts.filter(a => a.status === status).length})
                  </span>
                )}
                {status === 'ALL' && (
                  <span className="ml-1">({alerts.length})</span>
                )}
              </button>
            ))}
          </div>
        </div>
      </div>

      {filteredAlerts.length === 0 ? (
        <div className="text-center text-gray-500 py-8">
          <p>No {filter === 'ALL' ? '' : filter.toLowerCase()} alerts found.</p>
        </div>
      ) : (
        <div className="overflow-x-auto">
          <table className="table">
            <thead>
              <tr>
                <th>Room</th>
                <th>Current Temp</th>
                <th>Status</th>
                <th>Duration</th>
                <th>Last Updated</th>
              </tr>
            </thead>
            <tbody>
              {filteredAlerts.map(alert => (
                <tr key={alert.id}>
                  <td>
                    <div>
                      <div className="font-semibold">{alert.room_name}</div>
                      <div className="text-gray-500 text-sm">ID: {alert.room_id}</div>
                    </div>
                  </td>
                  
                  <td>
                    <div className="flex items-center gap-2">
                      <span className={`px-2 py-1 rounded text-sm font-mono ${getTemperatureBadgeColor(alert.current_temperature)}`}>
                        {alert.current_temperature}°C
                      </span>
                    </div>
                  </td>
                  
                  <td>
                    <StatusBadge status={alert.status} />
                  </td>
                  
                  <td>
                    {alert.duration_minutes ? (
                      <span className="text-gray-700">
                        {alert.duration_minutes} min
                      </span>
                    ) : (
                      <span className="text-gray-400">-</span>
                    )}
                  </td>
                  
                  <td>
                    <span className="text-gray-600 text-sm">
                      {formatDateTime(alert.timestamp)}
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}

      {/* Statistics Summary */}
      <div className="mt-6 pt-4 border-t border-gray-200">
        <div className="grid grid-cols-4 gap-4 text-center">
          <div>
            <div className="text-2xl font-bold text-gray-900">{alerts.length}</div>
            <div className="text-gray-500 text-sm">Total Rooms</div>
          </div>
          <div>
            <div className="text-2xl font-bold text-green-600">
              {alerts.filter(a => a.status === 'NORMAL').length}
            </div>
            <div className="text-gray-500 text-sm">Normal</div>
          </div>
          <div>
            <div className="text-2xl font-bold text-yellow-600">
              {alerts.filter(a => a.status === 'WARNING').length}
            </div>
            <div className="text-gray-500 text-sm">Warning</div>
          </div>
          <div>
            <div className="text-2xl font-bold text-red-600">
              {alerts.filter(a => a.status === 'CRITICAL').length}
            </div>
            <div className="text-gray-500 text-sm">Critical</div>
          </div>
        </div>
      </div>
    </div>
  );
}