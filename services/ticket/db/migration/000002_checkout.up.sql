CREATE TABLE lots (
 id UUID PRIMARY KEY,
 event_id UUID NOT NULL,
 price_cents BIGINT NOT NULL CHECK (price_cents > 0),
 currency CHAR(3) NOT NULL CHECK (currency ~ '^[A-Z]{3}$')
);
CREATE TABLE checkouts (
 id UUID PRIMARY KEY,
 event_id UUID NOT NULL,
 lot_id UUID NOT NULL REFERENCES lots(id),
 customer_id UUID NOT NULL,
 status TEXT NOT NULL CHECK (status IN ('reserved','paid','cancelled')),
 price_cents BIGINT NOT NULL CHECK (price_cents > 0),
 currency CHAR(3) NOT NULL,
 code TEXT,
 charge_id UUID,
 state_at_pay TEXT CHECK (state_at_pay IN ('paid','refunded')),
 confirmation_status TEXT NOT NULL DEFAULT 'pending' CHECK (confirmation_status IN ('pending','registered')),
 CHECK ((status = 'paid' AND code IS NOT NULL AND charge_id IS NOT NULL AND state_at_pay IS NOT NULL)
 OR (status <> 'paid' AND code IS NULL AND charge_id IS NULL AND state_at_pay IS NULL))
);
