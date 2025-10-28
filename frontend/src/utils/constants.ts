export const LOCATIONS = [
  'RACK-A-01-01',
  'RACK-A-01-02',
  'RACK-A-02-01',
  'RACK-A-02-02',
  'RACK-B-01-01',
  'RACK-B-01-02',
  'RACK-B-02-01',
  'RACK-B-02-02',
  'RACK-B-03-01',
  'RACK-B-03-02',
  'RACK-C-01-01',
  'RACK-C-01-02',
];

export const TEMPERATURE_RANGE = {
  MIN: -20,
  MAX: -16
};

export const TRANSFER_STATUS_COLORS = {
  REQUESTED: '#fbbf24', // yellow
  ACCEPTED: '#3b82f6',  // blue
  COMPLETED: '#10b981', // green
  REJECTED: '#ef4444',  // red
};

export const ALERT_STATUS_COLORS = {
  NORMAL: '#10b981',    // green
  WARNING: '#f59e0b',   // amber
  CRITICAL: '#ef4444',  // red
};

export function generateIdempotencyKey(): string {
  return `${Date.now()}-${Math.random().toString(36).substr(2, 9)}`;
}

export function formatDateTime(dateString: string): string {
  return new Date(dateString).toLocaleString('en-US', {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit'
  });
}

export function isTemperatureNormal(temp: number): boolean {
  return temp >= TEMPERATURE_RANGE.MIN && temp <= TEMPERATURE_RANGE.MAX;
}

export function getTemperatureStatus(temp: number): 'NORMAL' | 'WARNING' | 'CRITICAL' {
  if (isTemperatureNormal(temp)) return 'NORMAL';
  
  const deviation = Math.abs(temp - ((TEMPERATURE_RANGE.MIN + TEMPERATURE_RANGE.MAX) / 2));
  return deviation > 5 ? 'CRITICAL' : 'WARNING';
}