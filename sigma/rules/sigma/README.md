# Sigma Detection Rules — Railway Digital Twin

## Rules

| ID   | Rule | MITRE Technique | Severity |
|------|------|----------------|----------|
| 1001 | Signal Controller Access | T1190 | High |
| 1002 | Port Scan Detected | T1046 | Medium |
| 1003 | HQ → Station A Lateral Movement | T1021 | Critical |

## How these work

Sigma rules define detection logic in a vendor-neutral format.
These rules are converted to Elasticsearch queries and run against
Zeek and Suricata logs stored in Elasticsearch.

## Pipeline
Zeek logs + Suricata alerts → Elasticsearch → Sigma queries → Kibana alerts
