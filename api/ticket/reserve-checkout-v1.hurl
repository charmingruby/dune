POST {{base_url}}/v1/tickets
Content-Type: application/json
[Options]
variable: base_url=http://localhost:4000
variable: event_id=11111111-1111-4111-8111-111111111111
variable: lot_id=22222222-2222-4222-8222-222222222222
variable: customer_id=33333333-3333-4333-8333-333333333333
{
  "event_id": "{{event_id}}",
  "lot_id": "{{lot_id}}",
  "customer_id": "{{customer_id}}"
}
