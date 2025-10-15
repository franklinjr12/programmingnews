## ProgrammingNews

Collect the latest programming news for a topic, clean the scraped pages for LLM consumption, and generate a short AI-written summary.

### Features
- **Google Custom Search aggregation**: Queries recent results for a topic, plus a curated set of dev sites.
- **HTML cleaning for LLMs**: Strips scripts/styles/nav/etc., normalizes whitespace, removes URLs/entities.
- **Local result archiving**: Saves raw HTML, cleaned text, and JSON indexes under `results/DATE-topic`.
- **AI summary generation**: Uses OpenAI to produce a concise, 100‑word max summary of the cleaned results.

### Requirements
- **Go**: go 1.23+ (toolchain 1.24.8 as set in `go.mod`).
- **API keys**:
  - `API_KEY`: Google Custom Search API key
  - `SEARCH_ENGINE_ID`: Google Custom Search Engine (CX) id
  - `OPENAI_API_KEY`: OpenAI API key

### Quick start
1) Clone the repo, then create a `.env` in the project root:

```bash
API_KEY=your-google-api-key
SEARCH_ENGINE_ID=your-cse-id
OPENAI_API_KEY=your-openai-key
```

2) Run the program:

```bash
make run
```

By default it searches for the last 7 days of "go programming news" and writes outputs under `results/`.

### Usage
- To change the topic or time window, edit `main.go`:

```go
query := "go programming news"
daysAgo := 7
```

- Then run again:

```bash
make run
```

### Output layout
After a run, you’ll find a folder like `results/2025-10-15-go-programming-news/` containing:

- `raw/` — Original HTML pages (`<title>.html`).
- `cleaned/` — Cleaned, plain‑text versions of the same pages.
- `results_raw.json` — Full Google search response (combined broad + curated sites).
- `results_cleaned.json` — Map of file name to cleaned text.
- `summary.txt` — 100‑word maximum AI summary.

### How it works (brief)
- `SearchAPI` (in `searchapi.go`) calls Google CSE twice: a broad query and a curated-sites query, then merges the results.
- `StoreResults` (in `resultstorage.go`) fetches each link, saves raw HTML, cleans it using `CleanHTMLForLLM` (in `htmlparser.go`), and writes `results_cleaned.json`.
- `LlmInteract` (in `llmapi.go`) sends the cleaned results to OpenAI for a concise summary and saves it via `StoreLlmSummary`.

### Development notes
- Entrypoint: `main.go` (loads `.env`, executes search → store → summarize).
- Make target:

```bash
make run
```

### Troubleshooting
- Missing keys: Ensure `.env` has `API_KEY`, `SEARCH_ENGINE_ID`, and `OPENAI_API_KEY` (or set them in your shell env).
- Empty or irrelevant results: Adjust `query`/`daysAgo` in `main.go`, or broaden the curated sites in `searchapi.go`.
- Rate limits/HTTP errors: The program logs Google/OpenAI error bodies; retry later or reduce frequency.

### Limitations
- The main limitation was the poor results on the search, often not related to the topic at all.


