#!/usr/bin/env python3
"""Local authenticated Go API smoke test; does not connect to a LiveKit room."""
import argparse
import getpass
import json
import urllib.error
import urllib.request


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base", default="http://127.0.0.1:8081/api")
    args = parser.parse_args()
    token = getpass.getpass("Paste your existing AI Classroom login JWT (hidden): ").strip()
    if not token:
        raise SystemExit("Login JWT is required.")
    base = args.base.rstrip("/")

    def request(method, path, payload=None, bearer=token):
        data = None if payload is None else json.dumps(payload).encode()
        headers = {"Content-Type": "application/json"}
        if bearer:
            headers["Authorization"] = "Bearer " + bearer
        req = urllib.request.Request(base + path, data=data, method=method, headers=headers)
        try:
            with urllib.request.urlopen(req, timeout=15) as response:
                status, raw = response.status, response.read()
        except urllib.error.HTTPError as error:
            status, raw = error.code, error.read()
        return status, json.loads(raw) if raw else {}

    def check(label, status, expected, body):
        if status != expected:
            raise RuntimeError(f"{label}: expected {expected}, got {status}: {body.get('error', 'request failed')}")
        print(f"{label}: PASS ({status})")

    path = "/avatar/sessions"
    preferences = {"role": "python_backend_engineer", "experience": "fresher", "difficulty": "easy", "max_questions": 2}
    payload = {"mode": "interview", "interview": preferences}
    status, body = request("POST", path, payload, bearer="")
    check("Unauthenticated creation rejected", status, 401, body)
    status, body = request("POST", path, {"mode": "interview", "interview": {**preferences, "max_questions": 31}})
    check("Invalid preferences rejected", status, 400, body)
    session_id = None
    try:
        status, body = request("POST", path, payload)
        check("Authenticated session created", status, 201, body)
        session_id = body["id"]
        assert body["room"] == "ac-" + session_id and body["participant_token"]
        print("Private room and participant token: PASS (token hidden)")
        status, body = request("GET", path + "/" + session_id)
        check("Owner can read session", status, 200, body)
        assert body["status"] == "active"
        status, body = request("POST", path, payload)
        check("Second active session rejected", status, 409, body)
        status, body = request("POST", "/internal/avatar/sessions/" + session_id + "/claim", {})
        check("Student JWT rejected by internal worker API", status, 401, body)
        status, body = request("DELETE", path + "/" + session_id)
        check("Session terminated", status, 200, body)
        status, body = request("GET", path + "/" + session_id)
        check("Final status readable", status, 200, body)
        assert body["status"] == "ended"
        session_id = None
        print("AVATAR API SMOKE TEST: PASS (no media connection or avatar minutes)")
    finally:
        if session_id:
            try:
                request("DELETE", path + "/" + session_id)
            except Exception:
                print("Cleanup request failed. End the previous session from Mock Interview history.")


if __name__ == "__main__":
    main()
