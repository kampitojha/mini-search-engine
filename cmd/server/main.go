package main

import (
	"mini-search-engine/internal/index"
	"mini-search-engine/internal/search"
	"mini-search-engine/internal/crawler"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	var indexer *index.Indexer
	indexer = index.NewIndexer()

	r.GET("/stats", func(c *gin.Context) {
		totalDocs := len(indexer.Docs)
		totalTerms := len(indexer.InvertedIndex)
		lastCrawl := "N/A" // Stub, can be set after crawl
		c.JSON(200, gin.H{
			"total_docs": totalDocs,
			"total_terms": totalTerms,
			"last_crawl": lastCrawl,
		})
	})

	// Initialize indexer and search engine
	indexer := index.NewIndexer()
	r.GET("/debug/docs", func(c *gin.Context) {
		c.JSON(200, indexer.Docs)
	})


	// Crawl a real URL and index it
	crawler := crawler.NewCrawler("https://golang.org", 1)
	docs := crawler.CrawlOnce()
	for _, doc := range docs {
		indexer.AddRawDocument(doc)
	}

	searchEngine := search.NewSearchEngine(indexer)

	r.GET("/health", func(c *gin.Context) {
		c.String(200, "ok")
	})

	r.LoadHTMLGlob("web/templates/*")

	r.GET("/search", func(c *gin.Context) {
		q := c.Query("q")
		results := searchEngine.Search(q)
		c.HTML(200, "search.html", gin.H{
			"Query": q,
			"Results": results,
		})
	})

	r.Run(":8080")
}
