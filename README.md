# Railway Digital Twin Security Simulator

A virtual replica of railway IT/OT infrastructure for safely simulating
cyberattacks and evaluating security controls — without touching a real
railway network.

See `DEMO.md` for a step-by-step walkthrough script.

## Architecture
HQ (172.18.0.0/16) Station A (172.19.0.0/16)
├── soc-server :6000 ├── ticketing-server :5050
├── security-dashboard :8082 ├── passenger-display :8081
├── risk-api :7070 └── signal-controller :9000
├── Elasticsearch :9200
├── Logstash :5044
├── Kibana :5601
├── Filebeat
├── Prometheus :9090
├── Grafana :3000
├── cAdvisor :8085
├── node-exporter :9100
├── Suricata (IDS)
└── Zeek (IDS)

attacker (Station A) — used to simulate compromise

HQ and Station A are segmented via separate Docker networks, with an
explicit firewall rule (added to Docker's `DOCKER-USER` nftables chain)
enforcing isolation between them. See "Network segmentation" below.

## Running it

```bash
docker compose up -d --build
./reapply-segmentation.sh   # required after every Docker restart
```

Check everything's up:
```bash
docker ps
```

## Network segmentation

Publishing a container's port creates a rule that allows traffic to
reach it from anywhere Docker can route from — including the "other"
network — regardless of network membership. This was discovered by
testing a direct connection from Station A to HQ, which unexpectedly
succeeded.

**Fix:** an explicit rule in Docker's `DOCKER-USER` chain drops all
traffic between the two subnets in both directions.

**Known limitation:** this rule lives inside Docker Desktop's VM and
does not persist across restarts. Run `./reapply-segmentation.sh`
after every Docker Desktop restart or Mac reboot.

## Observability

- **Logs:** every container's output is captured by Docker, read by
  Filebeat, routed through Logstash, and stored in Elasticsearch.
  Browse via Kibana Discover (`railway-logs-*` data view).
- **Metrics:** cAdvisor and node-exporter expose container/host stats,
  scraped by Prometheus every 15s, visualized in Grafana.
- **Detection:** Suricata and Zeek watch Station A's network traffic.
  Suricata alerts are shipped (via a separate Filebeat input reading
  `eve.json`, filtered to alert events only) into the
  `suricata-alerts-*` index, tagged automatically with MITRE ATT&CK
  fields by a Logstash `translate` filter.

## Attack simulation

An `attacker` container (Kali-based, with `nmap` and `hydra`) sits on
Station A's network and is used to test the defenses above.

| Stage | Attack | Detection | MITRE ATT&CK |
|---|---|---|---|
| Reconnaissance | Nmap port scan against `signal-controller` | Suricata rule `sid:1000004` | T1046 — Network Service Scanning |
| Initial Access | Hydra brute-force against `ticketing-server`'s `/login` (weak default credentials: `admin`/`admin123`) | Suricata rule `sid:1000005` | T1110 — Brute Force |
| Lateral Movement | Pivot attempt from Station A into HQ | N/A — blocked by the segmentation rule before any traffic got through | — |

Every alert is tagged with `mitre_technique_id`, `mitre_tactic`, and
`mitre_technique_name` automatically via a Logstash lookup
(`logging/logstash/pipeline/mitre/`).

See the **Railway Digital Twin — SOC Dashboard** in Kibana for the
live alert timeline, MITRE tactic breakdown, and a searchable alert
table.

## Risk scoring API (`risk-api`)

A minimal Go service (`hq/risk-api/`) that queries Elasticsearch
directly:

- `GET /incidents` — the last hour of alerts, with MITRE tags
- `GET /risk` — a 0-100 risk score for the last 15 minutes, weighted
  by alert severity, plus a Low/Medium/High label and a breakdown by
  technique
- `GET /health` — basic liveness check

```bash
curl localhost:7070/risk
curl localhost:7070/incidents
```

## Automated containment

A background monitor inside `risk-api` polls Elasticsearch every 10
seconds for severity-1 alerts. When one appears, it calls the Docker
Engine API directly (over the mounted `/var/run/docker.sock`) to
disconnect the offending container from `station-a-net` -- no human
action required.

- `GET /containment` -- list all containment actions, active or
  released
- `GET /containment/release?id=<container_id>` -- manually reconnect
  a previously isolated container

**Security note:** giving `risk-api` access to the Docker socket
grants it full control over the Docker host, not just this project's
containers. This is acceptable for a local, isolated dev
environment, but a real deployment should front Docker with a
narrowly-scoped API instead of exposing the raw socket.

## Project structure
railway-digital-twin/
├── docker-compose.yml
├── reapply-segmentation.sh
├── DEMO.md
├── docs/
│ └── topology.md
├── hq/
│ ├── soc-server/
│ ├── security-dashboard/
│ └── risk-api/
├── station-a/
│ ├── ticketing-server/
│ ├── passenger-display/
│ └── signal-controller/
├── logging/
│ ├── filebeat/
│ └── logstash/pipeline/
│ └── mitre/ # MITRE lookup dictionaries
├── monitoring/prometheus/
├── suricata/
├── zeek/
└── attacker/

## Roadmap (Phase 2, after review)

- React security dashboard (replacing Kibana-as-dashboard)
- Fuller risk scoring (more signals beyond alert severity)
- Station B (IoT sensors, auth server) + Freight Yard (PLC/SCADA
  simulator)
- Kubernetes/Terraform versions of the stack
- Additional attack scenarios (ransomware simulation, DNS poisoning,
  insider threat, etc.)
