-- name: CreateEInvoice :exec
INSERT INTO einvoices (
    id,
    invoice_number,
    invoice_date,
    supplier_gstin,
    receiver_gstin,
    taxable_value,
    tax_amount,
    hsn_code,
    place_of_supply
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9
);