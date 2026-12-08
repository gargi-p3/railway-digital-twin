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

docker inspect soc-server --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}'

Then (replace the IP):

docker exec attacker python3 -c "
import socket
s = socket.socket()
s.settimeout(3)
try:
s.connect(('PASTE_IP', 6000))
print('CONNECTED')
except Exception as e:
print('BLOCKED:', e)
"


**Say:** "HQ and Station A are on separate networks. I actually found during testing that Docker's default port-publishing creates a loophole between them — so I added an explicit firewall rule. This confirms it's enforced: the connection times out."

## 4. Attack Stage 1 — Reconnaissance (2 min)

docker exec attacker nmap -p 1-9999 -Pn -T4 $(docker inspect signal-controller --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}')


**Say:** "I'm scanning the signal controller from a simulated compromised device — this is MITRE ATT&CK technique T1046, Network Service Scanning."

## 5. Attack Stage 2 — Initial Access (2 min)

docker exec attacker hydra -l admin -P /tmp/passwords.txt ticketing-server -s 5000 http-post-form "/login:username=^USER^&password=^PASS^:Invalid credentials"


**Say:** "The ticketing server has a weak default admin password — a realistic legacy-OT finding. Hydra brute-forces it in seconds. This is T1110, Brute Force."


## 5b. Automated Containment (1 min)

Within ~40 seconds of the brute-force attack, risk-api detects the
high-severity alert and automatically disconnects the attacker
container from Station A's network.
docker logs risk-api --tail 5


**Say:** "This isn't just detection -- the system responds automatically.
The moment that brute-force alert fired, risk-api called the Docker
API directly and cut the attacker off from the network. No human
had to act."

Check the dashboard's new "Automated Containment" panel at
`localhost:8082` -- it shows the isolated host live.

**Important: release it before continuing the demo, or further attack
commands will fail (the attacker genuinely has no network path
anymore):**

curl -s localhost:7070/containment | python3 -c "import sys,json; print(json.load(sys.stdin)['containments'][-1]['container_id'])"

Copy that ID, then:

curl -s "localhost:7070/containment/release?id=PASTE_ID_HERE"


## 6. Attack Stage 3 — Lateral Movement blocked (1 min)

Re-run the Step 3 connection test from the attacker container.

**Say:** "Even with that foothold, the attacker can't reach HQ — segmentation holds. Recon and initial access succeeded; lateral movement didn't."

## 7. Show the Security Dashboard (2 min)

Open: `http://localhost:8082`

**Say:** "This is the React security dashboard — a Go backend pulls live alert data from Elasticsearch, computes a risk score weighted by severity, and this dashboard polls it every 10 seconds. The risk gauge, the MITRE breakdown, and the incident table are all real, live data — not mocked."

## 8. Show it update live (1 min)

docker exec attacker nmap -p 1-9999 -Pn -T4 $(docker inspect signal-controller --format '{{range .NetworkSettings.Networks}}{{.IPAddress}}{{end}}')


Watch the dashboard — within ~30-40 seconds the risk score and incident table update automatically.

**Say:** "Watch the dashboard update on its own — no refresh needed. That's the full loop: attack, detection, MITRE tagging, risk scoring, all the way to the screen."

## 9. (Optional) Show the raw API and Kibana for depth (1 min)

curl -s localhost:7070/risk | python3 -m json.tool


Open `http://localhost:5601` → Dashboards → **Railway Digital Twin — SOC Dashboard** if asked for more detail on the underlying pipeline.

## 10. Show metrics — Grafana (1 min)

Open: `http://localhost:3000` → your saved CPU dashboard

**Say:** "Alongside detection, I also track live resource metrics for every container via Prometheus and cAdvisor."

## 11. Close (1 min)

**Say:** "This covers the full loop: segmented infrastructure, full visibility, real attack simulation, automated detection mapped to MITRE ATT&CK, a working risk-scoring API, and a real dashboard showing it all live. Next steps are automated containment and expanding the attack scenario library."
