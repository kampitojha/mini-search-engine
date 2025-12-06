package search

import (
	"mini-search-engine/internal/index"
	"mini-search-engine/internal/models"
	"strings"
)

type QueryResult struct {
	Doc   models.Document
	Score float64
}

type SearchEngine struct {
	Index *index.Indexer
}

func NewSearchEngine(idx *index.Indexer) *SearchEngine {
	return &SearchEngine{Index: idx}
}

func (se *SearchEngine) Search(query string) []QueryResult {
	tokens := tokenize(query)
	scores := make(map[models.DocID]float64)
	for _, token := range tokens {
		for _, docID := range se.Index.InvertedIndex[token] {
			scores[docID] += 1.0
		}
	}
	results := []QueryResult{}
	for docID, score := range scores {
		results = append(results, QueryResult{
			Doc:   se.Index.Docs[docID],
			Score: score,
		})
	}
	// TODO: sort by score
	return results
}

func tokenize(text string) []string {
	text = strings.ToLower(text)
	words := strings.Fields(text)
	return words
}
