package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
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
	log.Println("risk-api listening on :7000")
	log.Fatal(http.ListenAndServe(":7000", nil))
}
