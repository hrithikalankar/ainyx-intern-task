# User Management API

A simple API to manage users with age calculation.

## How to Run

1. Download the code
2. Open terminal in the project folder
3. Run: `go run cmd/server/main.go`
4. Server starts on: http://localhost:8080

## API Endpoints

- POST /users - Create user
- GET /users/1 - Get user with age
- PUT /users/1 - Update user
- DELETE /users/1 - Delete user
- GET /users - List all users
- GET /health - Check if server is running

## Test with PowerShell

```powershell
# Create user
$user = @{name = "John"; dob = "1990-01-01"} | ConvertTo-Json
Invoke-RestMethod -Uri "http://localhost:8080/users" -Method POST -Body $user -ContentType "application/json"

# Get user
Invoke-RestMethod -Uri "http://localhost:8080/users/1" -Method GET