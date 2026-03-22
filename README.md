# Socket Communication Demo (Go)

## 📌 Overview

This project demonstrates how two processes communicate using sockets in Go.
It supports both:

* Unix Domain Sockets (local IPC)
* TCP Sockets (network communication)

By running the same logic over different transport mechanisms, you can directly observe:

* How sockets work in practice
* The difference between local IPC vs network communication
* Performance differences between Unix socket vs TCP

---

## 🎯 Purpose

The goal of this project is to help you understand:

### 1. How socket-based communication works

This demo maps directly to core system concepts:

* `net.Listen()` → socket + bind + listen
* `Accept()` → creates a new connection socket
* `Read()` → reads from kernel socket buffer
* `Write()` → sends data via kernel

---

### 2. Process-to-process communication

You will run:

* Server process
* Client process

They communicate through:

* `/tmp/demo.sock` (Unix socket), or
* `127.0.0.1:8080` (TCP)

---

### 3. IPC vs Network

| Mode        | Type          | Uses Network? |
|-------------|---------------|---------------|
| Unix socket | Local IPC     | ❌ No         |
| TCP         | Network stack | ✅ Yes        |

---

### 4. Performance comparison

The client sends many messages and measures:

* Total time
* Average round-trip latency

This helps you see:

> Why Unix sockets are typically faster than TCP for local communication.

---

## 🚀 How to Run

### 🟢 Option 1: Unix Socket (Local IPC)

#### Step 1: Start server

```
go run server.go -network unix -address /tmp/demo.sock

// You should see:
// Server listening on unix /tmp/demo.sock
```

#### Step 2: Run client (in another terminal)

```
go run client.go -network unix -address /tmp/demo.sock -count 10000
```

---

### 🌍 Option 2: TCP (Network Stack)

#### Step 1: Start server

```
go run server.go -network tcp -address 127.0.0.1:8080
```

#### Step 2: Run client

```
go run client.go -network tcp -address 127.0.0.1:8080 -count 10000
```

---

## 📊 Example Output

```
Network: unix
Address: /tmp/demo.sock
Round trips: 10000
Total time: 120ms
Average per round trip: 12µs
```

```
Network: tcp
Address: 127.0.0.1:8080
Round trips: 10000
Total time: 250ms
Average per round trip: 25µs
```

👉 Exact numbers vary by system.

---

## 🧠 Key Concepts Illustrated

### 1. Socket lifecycle

```
Server:
socket → bind → listen → accept → read/write

Client:
socket → connect → read/write
```

---

### 2. Connection vs Data

* `Accept()` → handles connections
* `Read/Write()` → handles data

---

### 3. Kernel involvement

All communication goes through the OS kernel:

```
Client
  ↓
Kernel
  ↓
(Server kernel)
  ↓
Server
```

---

### 4. Transport difference

#### TCP (network path)

```
Process → Kernel → TCP → IP → NIC → Network → NIC → Kernel → Process
```

#### Unix socket (local path)

```
Process → Kernel → Process
```

---

## 🔬 What You Should Observe

When comparing Unix vs TCP:

* Unix socket → lower latency
* TCP → slightly slower due to network stack overhead

---


## 💡 Summary

This project helps you bridge the gap between:

* Concepts (socket, TCP, IPC)
* Real code execution

By running it, you should clearly understand:

> A socket is a kernel-managed communication endpoint, and applications use it (via APIs) to exchange data either through the network (TCP) or locally (Unix sockets).
