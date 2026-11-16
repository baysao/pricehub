-- 0005: one invoice per paid intent (idempotent issuance via the unique
-- constraint; numbers come from the inv_seq default).
ALTER TABLE invoices
    ADD CONSTRAINT invoices_payment_intent_id_key UNIQUE (payment_intent_id);
