CREATE TABLE customers (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL CHECK (length(trim(name)) > 0),
    email TEXT NOT NULL CHECK (length(trim(email)) > 0),
    document TEXT NOT NULL CHECK (length(trim(document)) > 0)
);
