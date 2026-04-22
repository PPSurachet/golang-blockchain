package main

import "time"

type Chant struct {
	ID          string    `gorm:"primaryKey;size:64" json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	PDFHash     string    `json:"pdfHash"`
	CreatedAt   time.Time `json:"createdAt"`
}

type BlockchainRecord struct {
	ChantID     string    `json:"chantId"`
	Title       string    `json:"title"`
	PDFHash     string    `json:"pdfHash"`
	Description string    `json:"description,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

type Block struct {
	Index        int                `json:"index"`
	Timestamp    time.Time          `json:"timestamp"`
	PreviousHash string             `json:"previousHash"`
	Hash         string             `json:"hash"`
	Records      []BlockchainRecord `json:"records"`
}

type Blockchain struct {
	Blocks []Block `json:"blocks"`
}

type ChantListResponse struct {
	Items      []Chant `json:"items"`
	Page       int     `json:"page"`
	PageSize   int     `json:"pageSize"`
	Total      int64   `json:"total"`
	TotalPages int     `json:"totalPages"`
	Search     string  `json:"search,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

type ProofResponse struct {
	Chant         Chant  `json:"chant"`
	BlockIndex    int    `json:"blockIndex"`
	BlockHash     string `json:"blockHash"`
	PreviousHash  string `json:"previousHash"`
	RecordedAt    string `json:"recordedAt"`
	MerkleLikeRef string `json:"merkleLikeRef"`
}
