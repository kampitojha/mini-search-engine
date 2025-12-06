package crawler

import (
    "net/http"
    "sync"
    "mini-search-engine/internal/models"
)

type CrawlJob struct {
    URL   string
    Depth int
}

type ConcurrentCrawler struct {
    StartURL string
    MaxPages int
    MaxDepth int
    Client   *http.Client
}

func NewConcurrentCrawler(startURL string, maxPages, maxDepth int) *ConcurrentCrawler {
	return &ConcurrentCrawler{
		StartURL: startURL,
		MaxPages: maxPages,
		MaxDepth: maxDepth,
		Client:   &http.Client{},
	}
}

func (cc *ConcurrentCrawler) Crawl() []models.RawDocument {
	jobs := make(chan CrawlJob, cc.MaxPages)
	results := make(chan models.RawDocument, cc.MaxPages)
	visited := make(map[string]bool)
	var mu sync.Mutex

	var wg sync.WaitGroup
	worker := func() {
		for job := range jobs {
			mu.Lock()
			if visited[job.URL] {
				mu.Unlock()
				continue
			}
			visited[job.URL] = true
			mu.Unlock()

			// Fetch and parse job.URL
			resp, err := cc.Client.Get(job.URL)
			if err == nil {
				defer resp.Body.Close()
				doc, err := ParseHTML(resp)
				if err == nil {
					results <- doc
					// Extract links if depth < max
					if job.Depth < cc.MaxDepth {
						for _, link := range ExtractLinks(resp) {
							mu.Lock()
							if !visited[link] && len(visited) < cc.MaxPages {
								jobs <- CrawlJob{URL: link, Depth: job.Depth + 1}
							}
							mu.Unlock()
						}
					}
				}
			}
		}
		wg.Done()
	}

	wg.Add(4) // 4 workers
	for i := 0; i < 4; i++ {
		go worker()
	}

	jobs <- CrawlJob{URL: cc.StartURL, Depth: 0}
	close(jobs)
	wg.Wait()
	close(results)

	docs := []models.RawDocument{}
	for doc := range results {
		docs = append(docs, doc)
	}
	return docs
}

func ParseHTML(resp *http.Response) (models.RawDocument, error) {
	// ... existing logic for parsing HTML ...
	return models.RawDocument{}, nil
}

func ExtractLinks(resp *http.Response) []string {
	// ... existing logic for extracting links ...
	return []string{}
}
