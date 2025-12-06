package models

type DocID int

type Document struct {
	ID      DocID
	URL     string
	Title   string
	Content string // full text
	Snippet string // excerpt
}

type RawDocument struct {
	URL     string
	Title   string
	Content string
}
