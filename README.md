# Go OTP Auth
- Swagger UI: http://localhost:8081 (points to the same OpenAPI spec)


## API Walkthrough


### 1) Request OTP


```
POST http://localhost:8080/auth/request-otp
Content-Type: application/json


{
"phone": "+49123456789"
}
```


**Response (200):**
```json
{ "message": "OTP generated (check server logs)" }
```


> The OTP is printed in the API container logs. With Docker:
>
> ```bash
> docker compose logs -f api | grep OTP
> ```


**Rate limit:** max **3** requests per phone in **10 minutes** → returns `429` after that.


### 2) Verify OTP → get JWT


```
POST http://localhost:8080/auth/verify-otp
Content-Type: application/json


{
"phone": "+49123456789",
"code": "123456"
}
```


**Response (200):**
```json
{
"token": "<jwt>",
"user": { "id": 1, "phone": "+49123456789", "registered_at": "2025-08-19T10:00:00Z" }
}
```


### 3) Authorized requests


Add header: `Authorization: Bearer <jwt>`


#### Get user by ID
```
GET http://localhost:8080/users/1
```


#### List users (pagination + search)
```
GET http://localhost:8080/users?search=+49&page=1&page_size=20
```


**Response (200):**
```json
{
"items": [ { "id": 1, "phone": "+49123456789", "registered_at": "2025-08-19T10:00:00Z" } ],
"total": 1,
"page": 1,
"page_size": 20
}
```


## Notes & Best Practices


- OTPs expire after **2 minutes** and are marked **used** upon successful verification.
- OTPs and rate-limit events are stored in Postgres to prevent replay across restarts.
- JWTs are signed with HS256; rotate `JWT_SECRET` in production and consider short TTLs.
- Phone format is not strictly validated — integrate a library like libphonenumber for strict checking.
- Add proper observability & structured logs in production.


## Extending


- Swap Postgres for Redis for OTP storage if you want even faster expiry semantics.
- Add `/me` endpoint to fetch the current user from JWT claims.
- Add admin-only routes to block users or export audit logs.