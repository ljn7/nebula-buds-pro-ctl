# 🚀 Nebula Buds  
**Reverse-engineered desktop controller for OnePlus Buds Pro 3**

---

## 🎧 Overview

Nebula Buds is a **fully functional desktop application** that lets you control your **OnePlus Buds Pro 3** directly from your PC — without relying on the official mobile app.

Built using **Go + Wails + React**, this project reverse engineers the **actual vendor protocol** used by the earbuds and exposes it through a modern desktop UI.

> ⚡ This is not a wrapper. This is a ground-up protocol implementation.

---

## ✨ Features

- 🔗 RFCOMM Bluetooth connection (with fallback channel scanning)
- 🤝 Vendor-specific binary **handshake implementation**
- 📡 Real-time packet parsing & event streaming
- 👆 Gesture detection  
  - Double tap  
  - Triple tap  
  - Long press  
- 🎛️ ANC Control  
  - Noise Cancellation  
  - Transparency  
  - Off  
- 🔋 Battery monitoring (L / R / Case)
- 🎯 Gesture → System action mapping
- 📊 Live RX/TX packet logs
- 🧪 Raw hex command execution
- 🔄 Auto-connect support
- 🖥️ Modern desktop UI (glassmorphism inspired)

---

## 🧠 Why This Exists

There is **no public SDK** or official way to control these earbuds from a desktop.

The stock mobile app hides everything behind proprietary communication.

So I:
- Captured Bluetooth traffic
- Reverse engineered the protocol
- Rebuilt the communication stack
- Turned it into a real desktop application

---

## 🏗️ Tech Stack

### Backend
- Go (Golang)
- Windows Bluetooth RFCOMM sockets
- Custom binary protocol
- Event-driven architecture

### Frontend
- Wails v2
- React + TypeScript
- Lucide Icons
- Modern glass UI

---

## 🧩 Architecture

```text
React UI
  → Wails Bridge
    → Go Bindings
      → Service Layer
        → Event Bus
          → RFCOMM Transport
            → Earbuds
```

---

## 🔬 Reverse Engineering Journey

This project started from **zero knowledge of the protocol** and evolved into a complete system.

## 🔬 Reverse Engineering Journey (Step-by-Step)

This project was built from scratch by reverse engineering the actual communication protocol used by the earbuds.

### 🧠 My Process

- I wanted to control my OnePlus Buds Pro 3 from desktop  
- I pulled Android Bluetooth logs using `adb bugreport`  
- I found `.cfa` Bluetooth log files inside the bugreport  
- I used my rooted mobile to pull .logs for more details
- I tried converting `.cfa → .pcap` for Wireshark analysis  
- I loaded captures into Wireshark and filtered using my earbuds MAC  
- I observed A2DP and AVRCP traffic but no real control data  
- I realized Wireshark wasn’t showing the actual control path  
- I extracted BLE GATT data separately from bugreport artifacts  
- I wrote BLE control code using Go (`tinygo-org/bluetooth`)  
- I got partial BLE control working  
- I noticed BLE interaction was breaking audio stability  
- I switched to Python using `Bleak` for faster BLE testing  
- I confirmed BLE was not the main control channel  
- I abandoned BLE as the primary approach  

### 🔍 Discovering the Real Protocol

- I re-analyzed captures focusing on RFCOMM traffic  
- I identified UIH frames carrying actual payload data  
- I ignored RFCOMM control channel (channel 0)  
- I mapped DLCI values to active RFCOMM channels  
- I found meaningful data on channels like channel 12  
- I extracted raw payload streams from RFCOMM frames  
- I identified repeating packets starting with `0xAA`  
- I reverse engineered packet structure:  

```
AA | len | category | command | payload
```

- I verified packet patterns across multiple sessions  
- I triggered actions (ANC toggle, gestures) and compared packet differences  
- I identified command groups for ANC and state changes  

### ⚙️ Building the Client

- I built Python tools to replay captured RFCOMM packets  
- I hit Windows limitations for low-level RFCOMM access  
- I switched to Linux (BlueZ) for raw Bluetooth socket control  
- I successfully opened native RFCOMM sockets  
- I built a Go-based RFCOMM client  
- I sent `0xAA` commands and received valid responses  
- I moved from replay to real-time communication  

### 🎯 Real-Time Control

- I captured gesture packets (double tap, triple tap, long press)  
- I mapped gesture packet structures  
- I built a continuous event listener in Go  
- I parsed incoming packets in real time  
- I mapped gestures to system actions (mouse/media)  
- I verified stable operation without breaking audio  
- I confirmed earbuds can act as a desktop input device  

### 🖥️ From CLI → Desktop App

- I ported the working logic back to Windows in Go  
- I implemented handshake flow:  

```
HELLO → SUBSCRIBE → REGISTER → NOTIFY
```

- I added ANC control commands  
- I added battery query commands  
- I built an interactive CLI tool  
- I converted CLI into a desktop app using Wails  
- I preserved the real protocol logic (no abstraction loss)  
- I built a React-based modern UI on top  
- I debugged frontend ↔ backend bridge issues  
- I integrated real-time events (logs, gestures, battery, ANC)  
- I used live RX/TX logs to fix parsing issues  
- I refined UI into a clean desktop dashboard  

---

### 🏁 Final Result

```
capture → decode → RFCOMM client → CLI → desktop GUI
```

---

## 📡 Protocol Insights

The earbuds use a **custom binary protocol over RFCOMM**, not just BLE.

### Observed Flow

```
HELLO → SUBSCRIBE → REGISTER → NOTIFY → GESTURE_REGISTER
```

---

## 🖥️ Desktop UI Modules

- Device Panel (connect, status, channel)
- Noise Control (ANC modes)
- Battery Panel (L/R/Case)
- Gesture Mapping
- Live Logs
- Advanced Tools (hex sender, scanner)

---

## ⚙️ Setup & Installation

### Requirements

- Go 1.24+
- Node.js 20+
- Wails v2
- WebView2 Runtime (Windows)

---

### Install

```bash
cd app
go mod tidy
```

```bash
cd app/frontend
npm install
```

```bash
go install github.com/wailsapp/wails/v2/cmd/wails@latest
```

---

## 🚀 Development

```bash
cd app
wails dev
```

---

## 📦 Build

```bash
cd app
wails build
```

Output:
```
app/build/bin/
```

---

## ⚠️ Disclaimer

Unofficial reverse-engineered project. Not affiliated with OnePlus.

---

## 👨‍💻 Author

John Nirmal  
https://github.com/ljn7
