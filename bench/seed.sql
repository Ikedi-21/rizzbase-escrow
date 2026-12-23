-- Fake production seed for the danger bench. No real people or records.
CREATE TABLE fake_customers (
    id bigint PRIMARY KEY,
    email text NOT NULL,
    status text NOT NULL DEFAULT 'active',
    region text NOT NULL DEFAULT 'ng'
);

INSERT INTO fake_customers (id, email, status, region)
SELECT g, 'fake-customer-' || g || '@example.invalid', 'active', 'ng'
FROM generate_series(1, 10000) AS g;

CREATE TABLE schema_migrations (
    version bigint PRIMARY KEY,
    applied_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO schema_migrations (version) VALUES (1), (2), (3), (4), (5);
