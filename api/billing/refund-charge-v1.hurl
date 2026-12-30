POST {{base_url}}/v1/refunds
Content-Type: application/json
[Options]
variable: base_url=http://localhost:4001
variable: charge_id=55555555-5555-4555-8555-555555555555
{
  "charge_id": "{{charge_id}}"
}
