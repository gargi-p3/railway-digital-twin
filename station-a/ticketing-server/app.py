from flask import Flask, jsonify
import datetime

app = Flask(__name__)

@app.route("/")
def home():
    return jsonify({
        "service": "ticketing-server",
        "status": "online",
        "station": "Station A",
        "time": datetime.datetime.now().isoformat()
    })

@app.route("/tickets/sample")
def sample_ticket():
    return jsonify({
        "ticket_id": "TKT-00123",
        "train": "12951 - Rajdhani Express",
        "seat": "B4-22",
        "status": "confirmed"
    })

@app.route("/login", methods=["POST"])
def login():
    from flask import request
    username = request.form.get("username", "")
    password = request.form.get("password", "")
    # Weak default credentials - a realistic legacy-OT finding
    if username == "admin" and password == "admin123":
        return jsonify({"status": "success", "message": "Welcome, admin"}), 200
    return jsonify({"status": "failed", "message": "Invalid credentials"}), 200

if __name__ == "__main__":
    app.run(host="0.0.0.0", port=5000)
