# An intentionally malformed test value exercises token parsing.
# The empty JSON object prevents a valid billing operation if it reaches the API.
POST {{billing_url}}/v1/charges
Authorization: Bearer invalid-test-token
Content-Type: application/json
{}

HTTP 401
