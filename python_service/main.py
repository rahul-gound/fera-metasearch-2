from fastapi import FastAPI

from .models import ProcessRequest, ProcessResponse
from .processing import process_results

app = FastAPI(title="Local MetaSearch Quality Layer")


@app.post("/process", response_model=ProcessResponse)
def process(payload: ProcessRequest) -> ProcessResponse:
    # Data flow: Go -> /process -> dedupe/score -> Go
    results, suggestions = process_results(payload.query, payload.results)
    return ProcessResponse(results=results, suggestions=suggestions)
