const form = document.getElementById("search-form");
const queryInput = document.getElementById("query");
const resultsEl = document.getElementById("results");
const statusEl = document.getElementById("status");
const timeEl = document.getElementById("search-time");
const totalEl = document.getElementById("total-results");
const suggestionsEl = document.getElementById("suggestions");

const defaultEngines = ["google", "duckduckgo", "bing"];

form.addEventListener("submit", async (event) => {
  event.preventDefault();
  const query = queryInput.value.trim();
  if (!query) {
    return;
  }

  const engines = Array.from(
    document.querySelectorAll("input[name='engine']:checked")
  ).map((input) => input.value);

  const payload = {
    query,
    engines: engines.length ? engines : defaultEngines,
    page: 1,
    language: "en",
  };

  statusEl.textContent = "Searching locally...";
  resultsEl.innerHTML = "";
  suggestionsEl.innerHTML = "";
  timeEl.textContent = "Search time: --";
  totalEl.textContent = "Total results: --";

  try {
    const response = await fetch("/api/search", {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(payload),
    });

    if (!response.ok) {
      throw new Error("Search failed.");
    }

    const data = await response.json();
    statusEl.textContent = "Search complete.";
    timeEl.textContent = `Search time: ${data.search_time.toFixed(2)}s`;
    totalEl.textContent = `Total results: ${data.total_results}`;
    renderSuggestions(data.suggestions || []);
    renderResults(data.results || []);
  } catch (error) {
    statusEl.textContent = "Unable to reach the backend. Ensure Go and Python services are running.";
  }
});

function renderSuggestions(suggestions) {
  if (!suggestions.length) {
    return;
  }
  const fragment = document.createDocumentFragment();
  suggestions.forEach((suggestion) => {
    const span = document.createElement("span");
    span.textContent = suggestion;
    fragment.appendChild(span);
  });
  suggestionsEl.appendChild(fragment);
}

function renderResults(results) {
  if (!results.length) {
    resultsEl.innerHTML = "<p>No results yet.</p>";
    return;
  }
  const fragment = document.createDocumentFragment();
  results.forEach((result) => {
    const card = document.createElement("article");
    card.className = "result";

    const title = document.createElement("h3");
    title.textContent = result.title;

    const link = document.createElement("a");
    link.href = result.url;
    link.textContent = result.url;
    link.target = "_blank";
    link.rel = "noreferrer";

    const badge = document.createElement("span");
    badge.className = "badge";
    badge.textContent = `${result.engine} • score ${result.score.toFixed(2)}`;

    const description = document.createElement("p");
    description.textContent = result.description;

    card.appendChild(title);
    card.appendChild(link);
    card.appendChild(badge);
    card.appendChild(description);
    fragment.appendChild(card);
  });
  resultsEl.appendChild(fragment);
}
