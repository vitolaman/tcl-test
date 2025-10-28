import React from 'react';
import { CreateTransfer } from '../components/CreateTransfer';
import { TemperatureAlerts } from '../components/TemperatureAlerts';
import { TransferList } from '../components/TransferList';

export function DashboardPage() {
  return (
    <div className="container">
      <div className="grid grid-cols-1 gap-8">
        <CreateTransfer />
        <TransferList 
          title="Recent Transfers"
          initialLimit={5}
          showPagination={false}
        />
        <TemperatureAlerts />
      </div>
    </div>
  );
}