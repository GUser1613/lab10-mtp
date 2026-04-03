from __future__ import annotations

import os
from typing import List

import httpx
from fastapi import FastAPI, HTTPException, Request
from pydantic import BaseModel, Field

GO_BASE_URL = os.getenv("GO_BASE_URL", "http://localhost:8080")

app = FastAPI(title="Python FastAPI Service", version="1.0.0")
app.state.go_base_url = GO_BASE_URL
app.state.go_transport = None


class SumRequest(BaseModel):
    numbers: List[int] = Field(..., min_length=1)


class SumResponse(BaseModel):
    sum: int


class UserInfo(BaseModel):
    id: int
    name: str


class ProfileRequest(BaseModel):
    user: UserInfo
    scores: List[float] = Field(..., min_length=1)


class ProfileResponse(BaseModel):
    user_id: int
    name: str
    score: float


async def _call_go(request: Request, path: str, payload: dict) -> dict:
    base_url = request.app.state.go_base_url
    transport = request.app.state.go_transport
    timeout = httpx.Timeout(5.0)
    async with httpx.AsyncClient(base_url=base_url, transport=transport, timeout=timeout) as client:
        resp = await client.post(path, json=payload)
    if resp.status_code >= 400:
        raise HTTPException(status_code=resp.status_code, detail=resp.text)
    return resp.json()


@app.get("/ping")
async def ping(request: Request) -> dict:
    base_url = request.app.state.go_base_url
    transport = request.app.state.go_transport
    async with httpx.AsyncClient(base_url=base_url, transport=transport, timeout=5.0) as client:
        resp = await client.get("/ping")
    if resp.status_code >= 400:
        raise HTTPException(status_code=resp.status_code, detail=resp.text)
    return {"go": resp.json()}


@app.post("/sum", response_model=SumResponse)
async def sum_numbers(request: Request, payload: SumRequest) -> SumResponse:
    data = await _call_go(request, "/sum", payload.model_dump())
    return SumResponse(**data)


@app.post("/profile/score", response_model=ProfileResponse)
async def profile_score(request: Request, payload: ProfileRequest) -> ProfileResponse:
    data = await _call_go(request, "/profile/score", payload.model_dump())
    return ProfileResponse(**data)
