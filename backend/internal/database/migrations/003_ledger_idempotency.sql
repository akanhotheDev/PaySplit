CREATE UNIQUE INDEX idx_ledger_allocation_debit_transfer
    ON ledger_entries (transfer_id)
    WHERE entry_type = 'allocation_debit'
      AND transfer_id IS NOT NULL;
