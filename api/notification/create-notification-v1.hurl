POST {{base_url}}/v1/notifications
Content-Type: application/json
[Options]
variable: base_url=http://localhost:4003
variable: ticket_id=44444444-4444-4444-8444-444444444444
variable: customer_id=33333333-3333-4333-8333-333333333333
variable: code=ABC123
variable: message=Purchase confirmed
{
  "ticket_id": "{{ticket_id}}",
  "customer_id": "{{customer_id}}",
  "code": "{{code}}",
  "message": "{{message}}"
}
