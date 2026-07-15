# Section 3 — Pub/Sub Memory Alert

## 1) Architecture (No Broker)

### Components
- **Publisher:** `web-vm` (runs the HTTP server + memory monitor)
- **Subscriber:** `subscriber.go` (standalone JSON-RPC server that prints alerts)

### Data Flow
1. Web-VM periodically reads its own memory stats.
2. If memory allocation crosses the threshold, Web-VM formats an alert message.
3. Web-VM dials the subscriber address and invokes `AlertService.Notify` via JSON-RPC.
4. Subscriber receives the message and prints it to stdout.

---

## 2) Manual Test Endpoint: `/consume-memory`

Web-VM exposes an endpoint to intentionally allocate memory:

GET /consume-memory?mb=X

- Allocates **X MB** and stores it in a global slice (e.g., `memoryHog`) so it is not garbage-collected.

### Example
From inside the Web-VM:

curl "http://localhost:8080/consume-memory?mb=350"

Expected behavior:
- Web-VM memory monitor detects allocation crossing **300 MB**.
- Web-VM sends one alert to the subscriber.

---

## 3) Files / Code Responsibilities

### `web-vm/main.go` (Publisher)
Contains:
- existing HTTP handlers (login/dashboard/images/PDFs, etc.)
- new handler: `/consume-memory`
- background goroutine (e.g., `startMemoryMonitor` / `startMemoryPublisher`)
- RPC client helper (e.g., `notifySubscriber`) that calls the subscriber

### `subscriber.go` (Subscriber)
Standalone program that:
- listens on TCP `:6666`
- registers an RPC service (e.g., `AlertService`)
- implements:


func (s *AlertService) Notify(msg string, reply *string) error
- prints received alerts to the console

---

## 4) How to Run

### Step 1 — Start the Subscriber (on Subscriber VM)

go run subscriber.go

You should see something like:
[Subscriber] Listening on :6666

### Step 2 — Start the Web-VM (on Web-VM)

go run main.go

### Step 3 — Trigger memory allocation

curl "http://localhost:8080/consume-memory?mb=350"

### Step 4 — Verify the alert
- **Subscriber console** should print the received alert message.
- **Web-VM console** should show a successful RPC call (or no error).

