CREATE TABLE einvoices (
    id TEXT PRIMARY KEY,
    invoice_number TEXT NOT NULL,
    invoice_date TIMESTAMPTZ NOT NULL,
    supplier_gstin TEXT NOT NULL,
    receiver_gstin TEXT NOT NULL,
    taxable_value NUMERIC(10, 2) NOT NULL,
    tax_amount NUMERIC(10, 2) NOT NULL,
    hsn_code TEXT NOT NULL,
    place_of_supply TEXT NOT NULL
);