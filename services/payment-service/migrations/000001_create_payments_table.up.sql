CREATE TYPE payment_status AS ENUM (
    'PENDING',
    'PAID',
    'FAILED',
    'EXPIRED'
);

CREATE TABLE payments (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    order_id            UUID UNIQUE NOT NULL,
    user_id             UUID NOT NULL,
    amount              NUMERIC(12, 2) NOT NULL,
    status              payment_status NOT NULL DEFAULT 'PENDING',
    snap_token          TEXT,
    snap_redirect_url   TEXT,
    midtrans_order_id   TEXT UNIQUE,
    paid_at             TIMESTAMP,
    created_at          TIMESTAMP DEFAULT NOW(),
    updated_at          TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_payments_order_id ON payments(order_id);
CREATE INDEX idx_payments_user_id ON payments(user_id);
CREATE INDEX idx_payments_midtrans_order_id ON payments(midtrans_order_id);