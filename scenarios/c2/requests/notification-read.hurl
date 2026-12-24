# The notifications collection supports GET in the application.
# C3 limits ticket callers to POST on this collection.
GET {{notification_url}}/v1/notifications

HTTP 200
