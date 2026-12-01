POST http://localhost:3000/api/v1/sessions
Content-Type: application/json
{
  "email": "",
  "password": "password"
}

HTTP 422
Content-Type: application/json
[Asserts]
jsonpath "$.error" isObject
jsonpath "$.error.email" == "should be not blank"

