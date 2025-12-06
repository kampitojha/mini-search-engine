package index

import (
	"github.com/dgraph-io/badger/v4"
	"encoding/json"
	"mini-search-engine/internal/models"
)

type BadgerStorage struct {
	DB *badger.DB
}

func NewBadgerStorage(path string) (*BadgerStorage, error) {
	db, err := badger.Open(badger.DefaultOptions(path))
	if err != nil {
		return nil, err
	}
	return &BadgerStorage{DB: db}, nil
}

func (bs *BadgerStorage) SaveDocument(doc models.Document) error {
	data, err := json.Marshal(doc)
	if err != nil {
		return err
	}
	return bs.DB.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte("doc:"+string(rune(doc.ID))), data)
	})
}

func (bs *BadgerStorage) SavePosting(term string, docIDs []models.DocID) error {
	data, err := json.Marshal(docIDs)
	if err != nil {
		return err
	}
	return bs.DB.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte("term:"+term), data)
	})
}

func (bs *BadgerStorage) LoadAll() (map[models.DocID]models.Document, map[string][]models.DocID, error) {
	docs := make(map[models.DocID]models.Document)
	index := make(map[string][]models.DocID)
	err := bs.DB.View(func(txn *badger.Txn) error {
		it := txn.NewIterator(badger.DefaultIteratorOptions)
		defer it.Close()
		for it.Rewind(); it.Valid(); it.Next() {
			item := it.Item()
			key := string(item.Key())
			if len(key) > 4 && key[:4] == "doc:" {
				var doc models.Document
				val, err := item.ValueCopy(nil)
				if err != nil {
					continue
				}
				json.Unmarshal(val, &doc)
				docs[doc.ID] = doc
			} else if len(key) > 5 && key[:5] == "term:" {
				var ids []models.DocID
				val, err := item.ValueCopy(nil)
				if err != nil {
					continue
				}
				json.Unmarshal(val, &ids)
				index[key[5:]] = ids
			}
		}
		return nil
	})
	return docs, index, err
}
