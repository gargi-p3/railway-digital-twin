import socket
import threading

SIGNAL_STATE = {"block_1": "GREEN", "block_2": "RED", "block_3": "GREEN"}

def handle_client(conn, addr):
    with conn:
        conn.sendall(b"SIGNAL-CONTROLLER READY\n")
        while True:
            data = conn.recv(1024)
            if not data:
                break
            command = data.decode().strip().upper()
            if command == "STATUS":
                reply = str(SIGNAL_STATE) + "\n"
            else:
                reply = f"UNKNOWN COMMAND: {command}\n"
            conn.sendall(reply.encode())

def main():
    host, port = "0.0.0.0", 9000
    with socket.socket(socket.AF_INET, socket.SOCK_STREAM) as s:
        s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
        s.bind((host, port))
        s.listen()
        print(f"signal-controller listening on {host}:{port}")
        while True:
            conn, addr = s.accept()
            threading.Thread(target=handle_client, args=(conn, addr), daemon=True).start()

if __name__ == "__main__":
    main()
