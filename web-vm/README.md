# Web-VM (Frontend / Gateway)

## Overview
`web-vm` is the user-facing HTTP service (UI + routing). It does **not** store or manage user data locally.  
For authentication and file/dashboard assets it communicates with other services via **JSON-RPC**:

- **Auth-VM**: user authentication (`AuthService.Login`)
- **File-VM**: dashboard images and PDFs (`FileService.GetDashboardImages`, `FileService.GetDashboardPDFs`)

## Responsibilities
- Serve login page and dashboard UI
- Send login credentials to Auth-VM via JSON-RPC
- Fetch dashboard assets (3 images + 2 PDFs) from File-VM via JSON-RPC
- Expose HTTP endpoints to render images/PDFs in the browser

## Tech Stack
- Go `net/http`
- Go RPC with **`net/rpc/jsonrpc`**
- HTML templates + CSS static assets

## Network / Ports
- Web-VM HTTP: `:8080`
- Auth-VM JSON-RPC: `:1234`
- File-VM JSON-RPC: `:2345`

Ensure Web-VM can reach Auth-VM and File-VM over TCP (firewall rules, VM network, etc.).

## Configuration
In `main.go`, set the correct addresses:
- `authRPC = "<AUTH_VM_IP>:1234"`
- `fileRPC = "<FILE_VM_IP>:2345"`

Example:
- `authRPC = "192.168.100.34:1234"`
- `fileRPC = "192.168.100.35:2345"`

## Project Structure (typical)
web-vm/
    main.go
    template/
        login.html
        dashboard.html
    static/
        style.css


## HTTP Routes
- `GET  /` -> login page
- `POST /login` -> performs JSON-RPC call to Auth-VM
- `GET  /dashboard` -> dashboard page (3 images + 2 PDFs layout)
- `GET  /img/1` `/img/2` `/img/3` -> proxies dashboard images from File-VM
- `GET  /pdf/1` `/pdf/2` -> proxies dashboard PDFs from File-VM (inline in browser)
- `GET  /logout` -> redirects to `/`

## Run
From inside `web-vm/`:
```bash
go mod tidy
go run main.go


## How to Test
1. **Start Auth-VM** (JSON-RPC on `:1234`)
   - run 'go run hash_convertor.go'

2. **Start File-VM** (JSON-RPC on `:2345`)

3. **Start Web-VM** (HTTP on `:8080`)

4. **Open the login page** in your browser:
   - `http://<WEB_VM_IP>:8080/`

5. **Login** using a valid user from Auth-VM `users.json`.

6. **Open the dashboard**:
   - `http://<WEB_VM_IP>:8080/dashboard`

7. **Test direct asset endpoints** (optional):
   - Image: `http://<WEB_VM_IP>:8080/img/1`
   - PDF: `http://<WEB_VM_IP>:8080/pdf/1`

