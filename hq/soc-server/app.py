from flask import Flask, jsonify
import datetime

app = Flask(__name__)

# This will grow over the next few weeks to pull real alerts
# from Elasticsearch/Suricata/Zeek. For now it's a stub that
# proves HQ has its own working service.

@app.route("/")
def home():
    return jsonify({
        "service": "soc-server",
        "status": "online",
        "role": "HQ - Security Operations Center",
        "time": datetime.datetime.now().isoformat()
    })

@app.route("/health")
def health():
    return jsonify({"status": "ok"})

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=6000)
