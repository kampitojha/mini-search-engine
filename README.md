# Mini Search Engine

A small search engine written from scratch in Go: it fetches a page, builds an inverted index from the text, and answers queries from a web page.

![Search page showing one result for "javascript runtime"](docs/screenshot.png)

*Here the start URL was set to nodejs.org. By default it is golang.org.*

## How it works

1. **Crawl.** On start, the server downloads one page and pulls out its title and text by walking the HTML tree.
2. **Index.** The text is lowercased, stripped to letters, and split into words. Common words like "the" and "of" are dropped. Each word then maps to the documents that contain it.
3. **Search.** Each query word is looked up in that map, and every match adds to a document's score.

## Run it

You need Go 1.23 or newer.

```sh
git clone https://github.com/kampitojha/mini-search-engine.git
cd mini-search-engine
go run ./cmd/server
```

Then open http://localhost:8080/search.

| Route | What it returns |
| --- | --- |
| `/search?q=go` | The search page with results |
| `/stats` | Number of documents and distinct terms |
| `/debug/docs` | Everything in the index, as JSON |
| `/health` | `ok` |

To index a different page, change the URL passed to `NewCrawler` in `cmd/server/main.go`.

## Not done yet

- It indexes a single page. The concurrent crawler in `internal/crawler` is a sketch: its parsing and link extraction are still stubs.
- The BadgerDB storage in `internal/index` is written but not connected, so the index lives in memory and is rebuilt on every start.
- Results are scored but not sorted, and snippets are empty.
- `configs/config.yaml` is not read yet.

## Code

```
cmd/server        HTTP server and routes (Gin)
internal/crawler  Fetching and parsing pages
internal/index    Tokenizer, inverted index, BadgerDB storage
internal/search   Query scoring
web/templates     Search page
```
