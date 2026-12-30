POST {{base_url}}/v1/charges
Content-Type: application/json
[Options]
variable: base_url=http://localhost:4001
variable: ticket_id=44444444-4444-4444-8444-444444444444
variable: amount_cents=5000
variable: currency=BRL
{
  "ticket_id": "{{ticket_id}}",
  "amount_cents": {{amount_cents}},
  "currency": "{{currency}}"
}
