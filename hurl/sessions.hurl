POST http://localhost:3000/api/v1/sessions
Content-Type: application/json
{
  "email": "manu@example.com",
  "password": "password"
}

HTTP 204
[Asserts]
cookie "session_token" exists

