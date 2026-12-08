package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type ESHit struct {
	Source struct {
		Timestamp          string `json:"@timestamp"`
		AlertSignature     string `json:"alert_signature"`
		AlertSeverity      string `json:"alert_severity"`
		SrcIP              string `json:"src_ip"`
		DestIP             string `json:"dest_ip"`
		MitreTechniqueID   string `json:"mitre_technique_id"`
		MitreTactic        string `json:"mitre_tactic"`
		MitreTechniqueName string `json:"mitre_technique_name"`
	} `json:"_source"`
}

type ESResponse struct {
	Hits struct {
		Hits []ESHit `json:"hits"`
	} `json:"hits"`
}

const esURL = "http://elasticsearch:9200/suricata-alerts-*/_search"

func fetchAlerts(windowMinutes, size int) ([]ESHit, error) {
	query := fmt.Sprintf(`{
		"size": %d,
		"sort": [{"@timestamp": "desc"}],
		"query": {
			"range": {"@timestamp": {"gte": "now-%dm"}}
		}
	}`, size, windowMinutes)

	resp, err := http.Post(esURL, "application/json", bytes.NewBufferString(query))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var esResp ESResponse
	if err := json.Unmarshal(body, &esResp); err != nil {
		return nil, fmt.Errorf("parse error: %v, body: %s", err, string(body))
	}

	return esResp.Hits.Hits, nil
}

func incidentsHandler(w http.ResponseWriter, r *http.Request) {
	hits, err := fetchAlerts(60, 50)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	type Incident struct {
		Timestamp string `json:"timestamp"`
		Signature string `json:"signature"`
		SrcIP     string `json:"src_ip"`
		DestIP    string `json:"dest_ip"`
		Technique string `json:"mitre_technique_id"`
		Tactic    string `json:"mitre_tactic"`
		TechName  string `json:"mitre_technique_name"`
	}

	incidents := []Incident{}
	for _, h := range hits {
		incidents = append(incidents, Incident{
			Timestamp: h.Source.Timestamp,
			Signature: h.Source.AlertSignature,
			SrcIP:     h.Source.SrcIP,
			DestIP:    h.Source.DestIP,
			Technique: h.Source.MitreTechniqueID,
			Tactic:    h.Source.MitreTactic,
			TechName:  h.Source.MitreTechniqueName,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":     len(incidents),
		"incidents": incidents,
	})
}

func riskHandler(w http.ResponseWriter, r *http.Request) {
	hits, err := fetchAlerts(15, 1000)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}

	score := 0
	breakdown := map[string]int{}

	for _, h := range hits {
		sevWeight := 10
		switch h.Source.AlertSeverity {
		case "1":
			sevWeight = 30
		case "2":
			sevWeight = 20
		case "3":
			sevWeight = 10
		}
		score += sevWeight
		if h.Source.MitreTechniqueName != "" {
			breakdown[h.Source.MitreTechniqueName]++
		}
	}

	if score > 100 {
		score = 100
	}

	level := "Low"
	if score >= 70 {
		level = "High"
	} else if score >= 30 {
		level = "Medium"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"risk_score":     score,
		"risk_level":     level,
		"window_minutes": 15,
		"alert_count":    len(hits),
		"breakdown":      breakdown,
	})
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

const stationNetwork = "railway-digital-twin_station-a-net"

var dockerClient = &http.Client{
	Transport: &http.Transport{
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return net.Dial("unix", "/var/run/docker.sock")
		},
	},
}

func dockerAPI(method, path string, body io.Reader) ([]byte, int, error) {
	req, err := http.NewRequest(method, "http://unix"+path, body)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := dockerClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	return data, resp.StatusCode, err
}

type networkInspect struct {
	Containers map[string]struct {
		Name        string `json:"Name"`
		IPv4Address string `json:"IPv4Address"`
	} `json:"Containers"`
}

func findContainerByIP(networkName, ip string) (id string, name string, err error) {
	data, status, err := dockerAPI("GET", "/networks/"+networkName, nil)
	if err != nil {
		return "", "", err
	}
	if status >= 300 {
		return "", "", fmt.Errorf("network inspect failed, status %d: %s", status, string(data))
	}
	var ni networkInspect
	if err := json.Unmarshal(data, &ni); err != nil {
		return "", "", err
	}
	for cid, info := range ni.Containers {
		if strings.HasPrefix(info.IPv4Address, ip+"/") {
			return cid, info.Name, nil
		}
	}
	return "", "", fmt.Errorf("no container found with IP %s on %s", ip, networkName)
}

func disconnectContainer(networkName, containerID string) error {
	body := fmt.Sprintf(`{"Container":"%s","Force":true}`, containerID)
	data, status, err := dockerAPI("POST", "/networks/"+networkName+"/disconnect", strings.NewReader(body))
	if err != nil {
		return err
	}
	if status >= 300 {
		return fmt.Errorf("disconnect failed, status %d: %s", status, string(data))
	}
	return nil
}

func reconnectContainer(networkName, containerID string) error {
	body := fmt.Sprintf(`{"Container":"%s"}`, containerID)
	data, status, err := dockerAPI("POST", "/networks/"+networkName+"/connect", strings.NewReader(body))
	if err != nil {
		return err
	}
	if status >= 300 {
		return fmt.Errorf("reconnect failed, status %d: %s", status, string(data))
	}
	return nil
}

type ContainmentRecord struct {
	ContainerName string    `json:"container_name"`
	ContainerID   string    `json:"container_id"`
	SourceIP      string    `json:"source_ip"`
	Reason        string    `json:"reason"`
	IsolatedAt    time.Time `json:"isolated_at"`
	Active        bool      `json:"active"`
}

var (
	containmentMu sync.Mutex
	containments  = map[string]*ContainmentRecord{}
)

func containmentMonitor() {
	for {
		time.Sleep(10 * time.Second)
		hits, err := fetchAlerts(1, 200)
		if err != nil {
			log.Println("containment: fetch error:", err)
			continue
		}

		seen := map[string]bool{}
		for _, h := range hits {
			if h.Source.AlertSeverity != "1" {
				continue
			}
			ip := h.Source.SrcIP
			if ip == "" || seen[ip] {
				continue
			}
			seen[ip] = true

			containmentMu.Lock()
			alreadyActive := false
			for _, c := range containments {
				if c.SourceIP == ip && c.Active {
					alreadyActive = true
					break
				}
			}
			containmentMu.Unlock()
			if alreadyActive {
				continue
			}

			id, name, err := findContainerByIP(stationNetwork, ip)
			if err != nil {
				log.Println("containment: could not map IP to container:", ip, err)
				continue
			}

			if err := disconnectContainer(stationNetwork, id); err != nil {
				log.Println("containment: disconnect failed for", name, ":", err)
				continue
			}

			log.Printf("containment: ISOLATED %s (%s) - severity-1 alert from %s\n", name, id, ip)

			containmentMu.Lock()
			containments[id] = &ContainmentRecord{
				ContainerName: name,
				ContainerID:   id,
				SourceIP:      ip,
				Reason:        "High-severity alert - automated containment",
				IsolatedAt:    time.Now(),
				Active:        true,
			}
			containmentMu.Unlock()
		}
	}
}

func containmentHandler(w http.ResponseWriter, r *http.Request) {
	containmentMu.Lock()
	defer containmentMu.Unlock()
	list := []*ContainmentRecord{}
	for _, c := range containments {
		list = append(list, c)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"count":        len(list),
		"containments": list,
	})
}

func releaseHandler(w http.ResponseWriter, r *http.Request) {
	containerID := r.URL.Query().Get("id")
	if containerID == "" {
		http.Error(w, "missing id query param", 400)
		return
	}
	containmentMu.Lock()
	rec, ok := containments[containerID]
	containmentMu.Unlock()
	if !ok || !rec.Active {
		http.Error(w, "no active containment for that id", 404)
		return
	}
	if err := reconnectContainer(stationNetwork, containerID); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	containmentMu.Lock()
	rec.Active = false
	containmentMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "released", "container": rec.ContainerName})
}

func enableCORS(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == "OPTIONS" {
			return
		}
		next(w, r)
	}
}

func main() {
	http.HandleFunc("/incidents", enableCORS(incidentsHandler))
	http.HandleFunc("/risk", enableCORS(riskHandler))
	http.HandleFunc("/health", enableCORS(healthHandler))
	go containmentMonitor()
	http.HandleFunc("/containment", enableCORS(containmentHandler))
	http.HandleFunc("/containment/release", enableCORS(releaseHandler))
	log.Println("risk-api listening on :7000")
	log.Fatal(http.ListenAndServe(":7000", nil))
}
