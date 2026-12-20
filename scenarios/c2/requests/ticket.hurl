POST {{ticket_url}}/v1/tickets/
Content-Type: application/json
{
  "event_id": "33333333-3333-4333-8333-333333333333",
  "lot_id": "22222222-2222-4222-8222-222222222222",
  "customer_id": "11111111-1111-4111-8111-111111111111"
}

HTTP 201
[Captures]
ticket_id: jsonpath "$.id"

POST {{ticket_url}}/v1/tickets/{{ticket_id}}/pay

HTTP 200
