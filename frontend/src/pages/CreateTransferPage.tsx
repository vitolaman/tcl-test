import React from 'react';
import { CreateTransfer } from '../components/CreateTransfer';
import { CreateTransferResponse } from '../types';

export function CreateTransferPage() {
  const handleTransferCreated = (transfer: CreateTransferResponse) => {
    // In a real app, you might navigate to the transfer detail page
    console.log('Transfer created:', transfer);
    
    // Optional: Show success notification or redirect
    // navigate(`/transfers/${transfer.transfer_id}`);
  };

  return (
    <div className="container">
      <CreateTransfer onTransferCreated={handleTransferCreated} />
    </div>
  );
}