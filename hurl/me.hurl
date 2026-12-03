POST http://localhost:3000/api/v1/sessions
Content-Type: application/json
{
  "email": "manu@example.com",
  "password": "password"
}

HTTP 204
[Asserts]
cookie "session_token" exists

GET http://localhost:3000/api/v1/me

HTTP 200
Content-Type: application/json
[Asserts]
jsonpath "$.user_id" isInteger
