# Auth-VM (Authentication Service)

## Overview
`auth-vm` is the dedicated authentication service. It is the **only** component responsible for storing/reading user credentials (via `users_hashed.json`) and validating logins.  
Other services (like `web-vm`) authenticate users by calling Auth-VM using **JSON-RPC over TCP**.

## Responsibilities
- Load user records from `users_hashed.json`
- Validate login requests (hash incoming plaintext password and compare with stored hash)
- Return authentication result + user role

## Tech Stack
- Go
- `net/rpc`
- `net/rpc/jsonrpc` (JSON-RPC over TCP)
- Local JSON datastore (`users_hashed.json`)

## Network / Port
- Auth-VM JSON-RPC server listens on: `:1234`  
Example used by Web-VM: `<AUTH_VM_IP>:1234`

## Project Structure (typical)
auth-vm/
  main.go
  hash_convertor.go
  users.json
  users_hashed.json

## RPC API
### Types
```go

Method: AuthService.Login
Args
type LoginArgs struct {
  Username string
  Password string
}

Reply
type LoginResponse struct {
  Success bool
  Message string
  Role    string
}

## Run
From inside auth-vm/:
    - Generate hashed users file: go run hash_convertor.go
    - Start Auth-VM: go run main.go

## How to Test
    - On auth-VM: ss -lntp | grep 1234
    - From Web-VM: nc -vz <AUTH_VM_IP> 1234

