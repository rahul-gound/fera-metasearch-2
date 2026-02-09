import re
from typing import Iterable, List, Tuple
from urllib.parse import urlparse

from .models import ProcessedResult, RawResult

SPAM_PATTERNS = ("sponsored", "advert", "click here", "promo")


def normalize_url(raw_url: str) -> str:
    parsed = urlparse(raw_url)
    host = parsed.netloc.lower()
    path = parsed.path.rstrip("/")
    if host:
        return f"{host}{path}"
    return parsed.path.rstrip("/") or raw_url.lower()


def tokenize_query(query: str) -> List[str]:
    tokens = re.findall(r"[a-z0-9]+", query.lower())
    return [token for token in tokens if len(token) > 2]


def is_spam(result: RawResult) -> bool:
    haystack = f"{result.title} {result.description}".lower()
    return any(pattern in haystack for pattern in SPAM_PATTERNS)


def score_result(result: RawResult, tokens: Iterable[str]) -> float:
    text = f"{result.title} {result.description}".lower()
    score = 1.0
    for token in tokens:
        score += text.count(token) * 0.6
    return score


def process_results(query: str, results: List[RawResult]) -> Tuple[List[ProcessedResult], List[str]]:
    tokens = tokenize_query(query)
    seen = set()
    processed: List[ProcessedResult] = []

    for result in results:
        if is_spam(result):
            continue
        normalized = normalize_url(result.url)
        if normalized in seen:
            continue
        seen.add(normalized)
        processed.append(
            ProcessedResult(
                title=result.title,
                url=result.url,
                description=result.description,
                engine=result.engine,
                score=score_result(result, tokens),
            )
        )

    processed.sort(key=lambda item: item.score, reverse=True)
    suggestions = build_suggestions(query, tokens)
    return processed, suggestions


def build_suggestions(query: str, tokens: List[str]) -> List[str]:
    base = query.strip() or "local search"
    suggestions = [f"{base} documentation", f"{base} tutorial"]
    if tokens:
        suggestions.append(f"{tokens[0]} examples")
    return suggestions
