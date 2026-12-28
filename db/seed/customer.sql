INSERT INTO customers (id, name, email, document)
VALUES ('11111111-1111-4111-8111-111111111111', 'Synthetic Customer', 'customer@example.test', 'synthetic-001')
ON CONFLICT (id) DO NOTHING;
