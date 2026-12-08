"""Run against a disposable API/database initialized with -demo. Uses only Python 3 stdlib."""
import json
import os
import uuid
from concurrent.futures import ThreadPoolExecutor
from urllib.error import HTTPError
from urllib.request import Request, urlopen

BASE = os.getenv("BASE_URL", "http://127.0.0.1:8080") + "/api/v1"

def call(method, path, body=None, token=None, expected=200):
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    data = None if body is None else json.dumps(body).encode()
    req = Request(BASE + path, data=data, headers=headers, method=method)
    try:
        response = urlopen(req, timeout=10)
    except HTTPError as exc:
        response = exc
    with response:
        content = json.load(response)
        assert response.status == expected, (method, path, response.status, content)
        return content

def signup():
    credentials = {"login_name": uuid.uuid4().hex, "password": uuid.uuid4().hex}
    call("POST", "/auth/register", dict(credentials, target_level="N3"))
    login = call("POST", "/auth/login", credentials)
    assert login["user"]["target_level"] == "N3"
    return login["token"]

def main():
    token = signup()
    def api(method, path, body=None, expected=200):
        return call(method, path, body, token, expected)
    assert len(api("GET", "/question-types")) == 17
    papers = api("GET", "/papers?kind=mock")
    paper = next(p for p in papers if p["title"] == "N3 原创阅读体验卷")
    def start(mode, **extra):
        new = api("POST", "/attempts", dict(mode=mode, **extra))
        return "/attempts/" + str(new["id"])
    path = start("mock_exam", paper_id=paper["id"])
    call("GET", path, token=signup(), expected=404)
    items = api("GET", path)["items"]
    assert len(items) == 2 and "correct_option_id" not in items[0]
    api("GET", path + "/result", expected=409)
    item = items[0]
    answer = path + "/items/" + str(item["id"]) + "/answer"
    api("PUT", answer, {"option_id": items[1]["options"][0]["id"]}, 400)
    assert api("PUT", answer, {"option_id": item["options"][0]["id"]})["result"] is None
    fav = "/me/favorites/" + str(item["question_id"])
    api("PUT", fav)
    api("PATCH", "/me/target-level", {"target_level":"N2"})
    assert api("GET", "/me")["target_level"] == "N2" and api("GET", "/me/favorites") == []
    assert api("GET", path)["level"] == "N3"
    def submit(_):
        return api("POST", path + "/submit")["summary"]
    with ThreadPoolExecutor(max_workers=4) as pool:
        assert all(s == {"total":2,"wrong":1,"correct":0,"unanswered":1} for s in pool.map(submit, range(4)))
    api("PATCH", "/me/target-level", {"target_level":"N3"})
    assert api("GET", "/me/mistakes")[0]["wrong_count"] == 1
    for mode in ("specialized", "mistakes", "favorites"):
        train = start(mode, type_code="reading_short", limit=1)
        q = api("GET", train)["items"][0]
        assert api("PUT", train+"/items/"+str(q["id"])+"/answer", {"option_id":q["options"][1]["id"]})["result"] == "correct"
        assert api("POST", train+"/submit")["summary"]["correct"] == 1
    past = os.getenv("TEST_PAST_ID")
    if past:
        real = start("past_exam", paper_id=int(past))
        assert api("POST", real+"/submit")["status"] == "submitted"
    api("PATCH", "/me/mistakes/"+str(item["question_id"]), {"resolved":True})
    assert not api("GET", "/me/mistakes")
    api("DELETE", fav)
    totals = api("GET", "/me/statistics?mode=mock_exam")[0]
    assert totals["total"] == 2 and totals["wrong"] == 1
    api("POST", "/auth/logout")
    api("GET", "/me", expected=401)
    print("PASS: defaults, isolation, answer validation, grading, concurrent submit, review and statistics")

if __name__ == "__main__":
    main()
