"""Deterministic lab-only HTTP server for QA TestForge. Never exposes on a public interface."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
import json

class LabHandler(BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path == '/health':
            value = {'status': 'up'}
        elif self.path == '/accounts/test-001':
            value = {'accountId': 'test-001', 'balance': 1000}
        else:
            self.send_error(404)
            return
        payload = json.dumps(value).encode()
        self.send_response(200)
        self.send_header('Content-Type', 'application/json')
        self.send_header('Content-Length', str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)

    def log_message(self, fmt, *args):
        return

if __name__ == '__main__':
    server = ThreadingHTTPServer(('127.0.0.1', 18080), LabHandler)
    print('QA TestForge local lab http://127.0.0.1:18080', flush=True)
    try:
        server.serve_forever()
    finally:
        server.server_close()
