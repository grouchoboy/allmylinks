POST http://localhost:3000/api/v1/sessions
Content-Type: application/json
{
  "email": "manu@example.com",
  "password": "password"
}

HTTP 201
Content-Type: application/json
[Asserts]
jsonpath "$.response.authentication_token" isString
jsonpath "$.response.authentication_token" not isEmpty
