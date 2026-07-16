import requests
from time import sleep

addr = "http://localhost:8000"

def question(message, workspace, selected_file, metadata):
    responce = requests.post(addr + "/q", json={
    "message":message,
    "workspace":workspace,
    "selected_file":selected_file,
    "metadata":metadata
    })
    return responce.json()["request_id"]

def get_result(request_id):
    responce = requests.get(
        addr + "/result/" + request_id)
    return responce.json()


if __name__ == "__main__":
    req_id = question("Hello", "workspace", "file.py", {"key": "value"})
    print("req_id", req_id)
    while 1:
        responce = get_result(req_id)
        print(responce)
        if responce["status"] != "not ready":
            break
        sleep(1)


