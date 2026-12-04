# Railway Digital Twin — Network Topology

## Overview

A virtual railway infrastructure where security teams can safely simulate
cyberattacks and evaluate defences — without touching a live network.
Every device is a Docker container. Every network is an isolated subnet
with explicit firewall rules enforcing segmentation.

---

## Network Diagram

```
┌─────────────────────────────────────────────────────────────────┐
│                        RAILWAY HQ                               │
│                      hq-net (172.18.x.x)                        │
│                                                                 │
│   ┌─────────────────┐        ┌──────────────────────────────┐   │
│   │   soc-server    │        │     security-dashboard       │   │
│   │  (Flask :5000)  │        │     (placeholder :3000)      │   │
│   │                 │        │     → React UI in Week 6     │   │
│   └────────┬────────┘        └──────────────┬───────────────┘   │
│            │                                │                   │
│   ┌────────┴────────────────────────────────┴───────────────┐   │
│   │              ELK Stack (Central Logging)                │   │
│   │                                                         │   │
│   │  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐  │   │
│   │  │Elasticsearch │  │   Logstash   │  │    Kibana    │  │   │
│   │  │  (:9200)     │◄─│   (:5044)    │  │   (:5601)    │  │   │
│   │  │  log store   │  │  log intake  │  │  log viewer  │  │   │
│   │  └──────────────┘  └──────┬───────┘  └──────────────┘  │   │
│   │                           │ (real logs — in progress)   │   │
│   └───────────────────────────┼─────────────────────────────┘   │
└───────────────────────────────┼─────────────────────────────────┘
                                │
          ╔═════════════════════╪══════════════════════╗
          ║   FIREWALL (nftables — DOCKER-USER chain)  ║
          ║   DROP all traffic: 172.18.x.x ↔ 172.19.x.x║
          ╚═════════════════════╪══════════════════════╝
                                │
┌───────────────────────────────┼─────────────────────────────────┐
│                       STATION A                                 │
│                   station-a-net (172.19.x.x)                    │
│                               │                                 │
│   ┌───────────────┐   ┌───────────────┐   ┌───────────────┐    │
│   │ticketing-     │   │  passenger-   │   │   signal-     │    │
│   │server         │   │  display      │   │   controller  │    │
│   │(Flask :6000)  │   │(Flask :6001)  │   │(Socket :9000) │    │
│   │               │   │               │   │               │    │
│   │Simulates      │   │Simulates      │   │Simulates      │    │
│   │ticket-selling │   │departures     │   │signalling HW  │    │
│   │backend        │   │board          │   │custom protocol│    │
│   └───────────────┘   └───────────────┘   └───────────────┘    │
└─────────────────────────────────────────────────────────────────┘


(Planned — not yet built)

┌─────────────────────────────────────────────────────────────────┐
│                       STATION B                                 │
│                                                                 │
│   ┌───────────────┐   ┌───────────────┐   ┌───────────────┐    │
│   │  IoT Sensors  │   │Network Switch │   │  Auth Server  │    │
│   └───────────────┘   └───────────────┘   └───────────────┘    │
└─────────────────────────────────────────────────────────────────┘

┌─────────────────────────────────────────────────────────────────┐
│                       FREIGHT YARD                              │
│                                                                 │
│   ┌───────────────┐   ┌───────────────┐   ┌───────────────┐    │
│   │ PLC Simulator │   │   Remote      │   │    SCADA      │    │
│   │               │   │  Monitoring   │   │   Gateway     │    │
│   └───────────────┘   └───────────────┘   └───────────────┘    │
└─────────────────────────────────────────────────────────────────┘
```

---

## Container Inventory

| Container            | Network       | Port  | Technology     | Status      |
|----------------------|---------------|-------|----------------|-------------|
| soc-server           | hq-net        | 5000  | Flask (Python) | ✅ Built     |
| security-dashboard   | hq-net        | 3000  | Placeholder    | ⏳ Week 6    |
| elasticsearch        | hq-net        | 9200  | ELK            | ✅ Built     |
| logstash             | hq-net        | 5044  | ELK            | ⏳ Wiring    |
| kibana               | hq-net        | 5601  | ELK            | ✅ Built     |
| ticketing-server     | station-a-net | 6000  | Flask (Python) | ✅ Built     |
| passenger-display    | station-a-net | 6001  | Flask (Python) | ✅ Built     |
| signal-controller    | station-a-net | 9000  | Python Socket  | ✅ Built     |

---

## Segmentation

Two isolated Docker networks enforce site boundaries:

- `hq-net` — `172.18.x.x` — HQ systems only
- `station-a-net` — `172.19.x.x` — Station A systems only

### Why published ports alone are not enough

Publishing a port (e.g. `ports: "6000:6000"`) creates a rule that allows
traffic in from **anywhere** — including other Docker networks — bypassing
network membership entirely. This was verified by testing: `ticketing-server`
(Station A) could reach `soc-server` (HQ) directly despite being on separate
networks.

### Fix — explicit deny via nftables

Firewall rules added to Docker's `DOCKER-USER` chain explicitly drop all
traffic between the two subnets regardless of published ports:

```bash
# Drop HQ → Station A
nft add rule ip filter DOCKER-USER \
  ip saddr 172.18.0.0/16 ip daddr 172.19.0.0/16 drop

# Drop Station A → HQ
nft add rule ip filter DOCKER-USER \
  ip saddr 172.19.0.0/16 ip daddr 172.18.0.0/16 drop
```

**Key lesson:** network isolation is not automatic — an explicit deny rule
is required to actually enforce it.

---

## Logging Architecture (ELK)

```
Container logs
      │
      ▼
  Logstash (:5044)        ← collects & parses logs
      │
      ▼
Elasticsearch (:9200)     ← stores & indexes logs
      │
      ▼
   Kibana (:5601)         ← visualise, search, alert
```

Current status: Elasticsearch and Kibana are running. Logstash has a
placeholder heartbeat input. Real container log ingestion is in progress
(next step).

---

## Attack Scenarios (Planned)

| Scenario                | Target                          |
|-------------------------|---------------------------------|
| Ransomware outbreak     | ticketing-server, soc-server    |
| Credential theft        | auth-server (Station B)         |
| Insider attack          | signal-controller               |
| USB malware             | maintenance laptop (planned)    |
| Lateral movement        | HQ → Station A (cross-network)  |
| Supply chain attack     | Any container image             |
| DDoS                    | passenger-display, ticketing    |
| Rogue Wi-Fi AP          | station-a-net                   |
| ARP spoofing            | station-a-net switch            |
| DNS poisoning           | hq-net                          |
| Privilege escalation    | Any container                   |

---

## Build Order & Rationale

```
Week 1  Network foundation     hq-net + station-a-net created
Week 2  Core services          5 containers built and running
Week 3  Segmentation           Proved ports bypass isolation → fixed with nftables
Week 4  Documentation          README + this topology diagram
Week 5  Visibility (ELK)       Elasticsearch, Logstash, Kibana added
Week 6  Real log ingestion     Wire container logs into Logstash  ← current
Week 6  SOC dashboard          React UI on security-dashboard
Week 7+ Attack simulation      Launch scenarios, detect via Kibana
```

> You need something worth watching before you build the thing that watches
> it — logging came after the topology existed, not before.
