package index

import "mini-search-engine/internal/models"

type Storage interface {
	SaveDocument(doc models.Document) error
	SavePosting(term string, docIDs []models.DocID) error
	LoadAll() (map[models.DocID]models.Document, map[string][]models.DocID, error)
}
