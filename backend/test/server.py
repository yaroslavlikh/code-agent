from fastapi import FastAPI, Request
import uvicorn
import asyncio
import requests

addr = "http://localhost:8000"
app = FastAPI()

@app.post("/q")
async def read_root(Request: Request):
    body_json = await Request.json()
    print(body_json)
    asyncio.create_task(very_important_work(body_json["request_id"]))
    return {200: "OK"}

async def very_important_work(req_id):
    await asyncio.sleep(5)
    responce = requests.post(
        addr + "/update/" + req_id,
        json={
            "request_id": req_id,
            "action": "update",
            "path":"path",
            "old_content":"old_content",
            "content":"new_content",
            "explanation": "explanation"
        }
    )
    print(responce.status_code)
    print(responce.json())

if __name__ == "__main__":
    uvicorn.run("server:app", host="localhost", port=8080, reload=True)