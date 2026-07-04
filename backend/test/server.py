from fastapi import FastAPI, Request
import uvicorn

app = FastAPI()

@app.post("/")
async def read_root(Request: Request):
    body_json = await Request.json()
    print(body_json)
    return {200: "OK"}

if __name__ == "__main__":
    uvicorn.run("server:app", host="localhost", port=8080, reload=True)