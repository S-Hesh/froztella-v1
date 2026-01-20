# Froztella POS System v1.0 🍧

![Status](https://img.shields.io/badge/Status-Production%20Ready-success)
![Stack](https://img.shields.io/badge/Tech-Go%20%2B%20Svelte%20%2B%20SQLite-blue)
![Platform](https://img.shields.io/badge/Platform-Windows%20%7C%20Wails-0078D6)

**Froztella POS** is a high-performance, offline-first Point of Sale and Inventory Management system engineered for high-throughput retail environments. It was architected to solve the latency and reliability issues common in cloud-based POS solutions by leveraging a **Native "Thick Client" Monolithic Architecture**.

Currently deployed and operational at **Froztella Cafe** (Anuradhapura, Sri Lanka), handling 12-hour active shifts without downtime.

---

## 🏗️ Architectural Overview

The system abandons the traditional REST API overhead in favor of **Wails**, utilizing Go's speed for logic and Svelte's reactivity for UI, bridging them via high-speed IPC (Inter-Process Communication).

### The Stack Strategy
| Component | Technology | Engineering Justification |
| :--- | :--- | :--- |
| **Backend** | **Go (Golang)** | Selected for strict type safety, zero-dependency binary distribution, and superior concurrency handling via Mutex locking for inventory management. |
| **Frontend** | **Svelte** | Chosen over React for its compiler-based approach, eliminating the Virtual DOM overhead to run smoothly on low-spec POS hardware. |
| **Bridge** | **Wails v2** | Provides a native OS window (WebView2) with near-zero latency bindings between Go structs and JS objects. |
| **Persistence** | **SQLite (ModernC)** | Configured in **WAL (Write-Ahead Logging)** mode to enable concurrent reads/writes without locking the UI thread during peak hours. |

### Core Design Patterns
1.  **Dependency Injection (DI):** The main `App` struct injects the database connection into decoupled Service Layers (`InventoryService`, `POSService`, `ReportService`), ensuring testability and modularity.
2.  **Atomic Transaction Engine:**
    * **Challenge:** Power failure during a sale could result in deducted stock but no recorded payment (Data Drift).
    * **Solution:** All inventory deductions and sales recording are wrapped in a single **ACID Transaction**. If any step fails or power is lost, the entire operation rolls back instantly.
3.  **Global Print Engine:**
    * A detached, store-subscribed component handles thermal printing independently of the UI router. This allows "Reprint Receipt" functionality from historical reports without reloading the POS interface context.

---

## 🛡️ Security & Integrity Audit

Designed with a "Zero-Trust" approach to data integrity on local hardware:

* **Race Condition Mitigation:** Uses `sync.Mutex` locks on the `ProcessSale` function. This prevents "Double Spend" scenarios where rapid-clicking could sell the same inventory item twice before the database updates.
* **SQL Injection Proof:** All database interactions utilize **Parameterized Queries** via Go's `database/sql` package, rendering input-based attacks impossible.
* **Timezone Sovereignty:** Implements `RFC3339` timestamping to force browser/OS synchronization, ensuring reports remain accurate even if the machine is offline or timezone settings drift.
* **Data Sovereignty:** Full local database ownership (`C:\Users\%USERNAME%\.froztella`). No cloud dependency means zero downtime during ISP outages.

---

## 🚀 Key Features

### 1. Hybrid UI/UX Strategy
A deliberate design choice for long-duration usage:
* **Front of House (POS):** High-contrast **Light Mode** for daylight readability and quick visual scanning.
* **Back of House (Inventory/Reports):** Eye-strain reducing **Dark Mode** for administrative tasks.

### 2. Intelligent Inventory
* **Recipe Linking:** Products are linked to raw materials (e.g., *1 Cappuccino = 15g Coffee Bean + 100ml Milk*).
* **Real-time Deduction:** Stock is calculated and deducted at the ingredient level instantly upon checkout.

### 3. Thermal Hardware Integration
* Native support for **80mm Thermal Printers** (e.g., Birch CV2).
* Custom CSS `@page` directives eliminate browser margins for a perfect "Slip Layout."
* **Offline Mode Support:** Receipt generation creates a deep copy of the cart state, ensuring prints are accurate even if the live cart is modified immediately after.

### 4. Enterprise Reporting
* Daily & Monthly Sales analytics.
* **Native PDF Generation:** Generates audit-ready PDFs using `gofpdf`, integrated with the native Windows "Save As" dialog for file system permission compliance.

---

## 📸 Real-World Deployment

### The Interface
*Clean, touch-friendly UI built with Svelte.*
*(Placeholder for your screenshot: `image_5b7109.png` or `image_255485.png`)*

### The Receipt Output
*Precision aligned 80mm thermal printout generated via the Global Print Engine.*
*(Placeholder for your screenshot: `WhatsApp Image...`)*

---

## 🛠️ Installation & Setup

**Prerequisites:** Windows 10/11 with WebView2 Runtime.

1.  **Clone the Repo:**
    ```bash
    git clone [https://github.com/YourUsername/froztella-pos.git](https://github.com/YourUsername/froztella-pos.git)
    cd froztella-pos
    ```

2.  **Dev Mode (Hot Reload):**
    ```bash
    wails dev
    ```

3.  **Production Build:**
    ```bash
    wails build -clean -upx
    ```
    *This generates a single, optimized `.exe` file (~15MB).*

---

## 🔮 Future Roadmap (v1.1)
* [ ] Cloud Backup Sync (Google Drive API Integration).
* [ ] Multi-terminal support via PostgreSQL migration.
* [ ] User Access Control (Admin vs. Cashier roles).

---

> **Engineer's Note:** This project demonstrates that for small-to-medium businesses, a well-architected **Local Monolith** often outperforms SaaS solutions in speed, reliability, and cost of ownership.

**Developed by:** Sakindu Ranepura / HexA
**Contact:** www.linkedin.com/in/sakindu-heshan-a8b7b32b5
