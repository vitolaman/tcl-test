import React from 'react';
import { TransferList } from '../components/TransferList';

export function TransfersPage() {
  return (
    <div className="container">
      <TransferList 
        title="All Transfers"
        initialLimit={20}
        showPagination={true}
      />
    </div>
  );
}