CREATE TABLE notifications (
 id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
 ticket_id uuid NOT NULL UNIQUE,
 customer_id uuid NOT NULL,
 name text NOT NULL,
 email text NOT NULL,
 code text NOT NULL,
 message text NOT NULL,
 created_at timestamptz NOT NULL DEFAULT now()
);
