package index

import (
    "regexp"
    "sync"
    "strings"
    "mini-search-engine/internal/models"
)

type Indexer struct {
	Docs          map[models.DocID]models.Document
	InvertedIndex map[string][]models.DocID
	NextID        models.DocID
	mu            sync.RWMutex
}

func NewIndexer() *Indexer {
	return &Indexer{
		Docs:          make(map[models.DocID]models.Document),
		InvertedIndex: make(map[string][]models.DocID),
		NextID:        1,
	}
}

func (idx *Indexer) AddRawDocument(raw models.RawDocument) models.DocID {
	idx.mu.Lock()
	defer idx.mu.Unlock()
	id := idx.NextID
	doc := models.Document{
		ID:      id,
		URL:     raw.URL,
		Title:   raw.Title,
		Content: raw.Content,
		Snippet: "", // can be set later
	}
	idx.Docs[id] = doc
	// Simple tokenizer: split by space, lowercase
	for _, word := range tokenize(raw.Content) {
		idx.InvertedIndex[word] = append(idx.InvertedIndex[word], id)
	}
	idx.NextID++
	return id
}

func tokenize(text string) []string {
	return Tokenize(text)
}

func Tokenize(text string) []string {
    var stopwords = map[string]bool{"the":true, "and":true, "is":true, "in":true, "to":true, "of":true, "a":true, "an":true}
    re := regexp.MustCompile(`[^a-zA-Z]+`)
    text = strings.ToLower(text)
    text = re.ReplaceAllString(text, " ")
    words := strings.Fields(text)
    filtered := []string{}
    for _, w := range words {
        if len(w) < 2 || stopwords[w] {
            continue
        }
        filtered = append(filtered, w)
    }
    return filtered
}
