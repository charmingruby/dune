# Customer migrations

`000001_create_customers` creates the customer-owned records table. Apply it
with `task customer:mig:up` from the repository root before starting the API.
The down migration drops customer records; use only when intentionally
removing this data.
