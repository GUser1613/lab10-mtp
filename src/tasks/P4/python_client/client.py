import asyncio
import os
import sys

import websockets


async def chat(uri: str, message: str) -> None:
    async with websockets.connect(uri) as websocket:
        await websocket.send(message)
        reply = await websocket.recv()
        print(reply)


if __name__ == "__main__":
    base = os.getenv("WS_URL", "ws://localhost:8090/ws")
    name = os.getenv("WS_NAME", "ivan")
    msg = " ".join(sys.argv[1:]) if len(sys.argv) > 1 else "hello"
    url = f"{base}?name={name}"
    asyncio.run(chat(url, msg))
