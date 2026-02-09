from typing import List

from pydantic import BaseModel


class RawResult(BaseModel):
    title: str
    url: str
    description: str
    engine: str


class ProcessRequest(BaseModel):
    query: str
    results: List[RawResult]


class ProcessedResult(BaseModel):
    title: str
    url: str
    description: str
    engine: str
    score: float


class ProcessResponse(BaseModel):
    results: List[ProcessedResult]
    suggestions: List[str]
