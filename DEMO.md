# Railway Digital Twin — Demo Script

Run through in order. Each section: what to click/type, what to say.

## 0. Before you start
cd ~/Desktop/railway-digital-twin
docker ps # confirm all containers are up
./reapply-segmentation.sh # restores the HQ/Station A firewall rule (wiped on every restart)

## 1. Architecture (1 min)

Open `docs/topology.md` in a Mermaid viewer (mermaid.live).

**Say:** "This is a virtual replica of a railway's network — HQ and a station, each on its own segmented Docker network, with full observability and intrusion detection layered on top."

## 2. Show the real infrastructure (1 min)
docker ps

**Say:** "15 real containers — the railway services themselves, a full ELK logging stack, Prometheus/Grafana for metrics, Suricata and Zeek for detection, and an attacker container I use to actually test the defenses."

## 3. Prove network segmentation (2 min)

docker inspect soc-server --format ‘{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}’
Then (replace the IP):
docker exec attacker python3 -c “
import socket
s = socket.socket()
s.settimeout(3)
try:
s.connect((‘PASTE_IP’, 6000))
print(‘CONNECTED’)
except Exception as e:
print(‘BLOCKED:’, e)
“
**Say:** "HQ and Station A are on separate networks. I actually found during testing that Docker's default port-publishing creates a loophole between them — so I added an explicit firewall rule. This confirms it's enforced: the connection times out."

## 4. Attack Stage 1 — Reconnaissance (2 min)docker exec attacker nmap -p 1-9999 -Pn -T4 $(docker inspect signal-controller --format ‘{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}’)
**Say:** "I'm scanning the signal controller from a simulated compromised device — this is MITRE ATT&CK technique T1046, Network Service Scanning."

## 5. Attack Stage 2 — Initial Access (2 min)docker exec attacker hydra -l admin -P /tmp/passwords.txt ticketing-server -s 5000 http-post-form “/login:username=^USER^&password=^PASS^:Invalid credentials”

**Say:** "The ticketing server has a weak default admin password — a realistic legacy-OT finding. Hydra brute-forces it in seconds. This is T1110, Brute Force."

## 6. Attack Stage 3 — Lateral Movement blocked (1 min)

Re-run the Step 3 connection test from the attacker container.

**Say:** "Even with that foothold, the attacker can't reach HQ — segmentation holds. Recon and initial access succeeded; lateral movement didn't."

## 7. Show detection — Kibana SOC Dashboard (2 min)

Open: `http://localhost:5601` → Dashboards → **Railway Digital Twin — SOC Dashboard**

**Say:** "Every alert from Suricata flows through Logstash into Elasticsearch, tagged automatically with its MITRE technique, tactic, and name. This dashboard shows the attack timeline and a searchable alert table — real detections, not canned data."

## 8. Show the risk API (1 min)
 curl -s localhost:7070/risk | python3 -m json.tool
curl -s localhost:7070/incidents | python3 -m json.tool

**Say:** "A small Go service pulls live data from Elasticsearch and computes a risk score — weighted by alert severity — plus a feed of recent incidents. This is the start of the automated response layer."

## 9. Show metrics — Grafana (1 min)

Open: `http://localhost:3000` → your saved CPU dashboard

**Say:** "Alongside detection, I also track live resource metrics for every container via Prometheus and cAdvisor."

## 10. Close (1 min)

**Say:** "This covers the full loop: segmented infrastructure, full visibility, real attack simulation, automated detection mapped to MITRE ATT&CK, and a basic risk-scoring API. Next steps are a full React dashboard, automated containment, and expanding the attack scenario library."
