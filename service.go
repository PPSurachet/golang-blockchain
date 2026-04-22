package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const maxUploadSize = 20 << 20 // 20MB

type ChantService struct {
	repo  *ChantRepository
	chain *ChainStore
	mu    sync.Mutex
}

func NewChantService(repo *ChantRepository, chain *ChainStore) *ChantService {
	return &ChantService{repo: repo, chain: chain}
}

func (s *ChantService) CreateChant(ctx context.Context, title, description string, file multipart.File, filename, contentType string) (Chant, error) {
	title = strings.TrimSpace(title)
	description = strings.TrimSpace(description)
	if title == "" {
		return Chant{}, fmt.Errorf("title is required")
	}
	if !isPDF(filename, contentType) {
		return Chant{}, fmt.Errorf("uploaded file must be a pdf")
	}

	pdfHash, err := hashReader(file)
	if err != nil {
		return Chant{}, fmt.Errorf("failed to hash pdf")
	}

	chant := Chant{
		ID:          fmt.Sprintf("ch_%d", time.Now().UnixNano()),
		Title:       title,
		Description: description,
		PDFHash:     pdfHash,
		CreatedAt:   time.Now().UTC(),
	}

	record := BlockchainRecord{
		ChantID:     chant.ID,
		Title:       chant.Title,
		Description: chant.Description,
		PDFHash:     chant.PDFHash,
		CreatedAt:   chant.CreatedAt,
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	err = s.repo.WithTransaction(ctx, func(txRepo *ChantRepository) error {
		if err := txRepo.Create(ctx, &chant); err != nil {
			return fmt.Errorf("failed to save chant in database")
		}
		if err := s.chain.AppendRecord(record); err != nil {
			return fmt.Errorf("failed to append blockchain record")
		}
		return nil
	})
	if err != nil {
		return Chant{}, err
	}

	return chant, nil
}

func (s *ChantService) ListChants(ctx context.Context, search string, page, pageSize int) (ChantListResponse, error) {
	chants, total, err := s.repo.List(ctx, search, page, pageSize)
	if err != nil {
		return ChantListResponse{}, err
	}

	totalPages := int(total / int64(pageSize))
	if total%int64(pageSize) != 0 {
		totalPages++
	}

	return ChantListResponse{
		Items:      chants,
		Page:       page,
		PageSize:   pageSize,
		Total:      total,
		TotalPages: totalPages,
		Search:     strings.TrimSpace(search),
	}, nil
}

func (s *ChantService) GetChant(ctx context.Context, chantID string) (Chant, error) {
	return s.repo.GetByID(ctx, chantID)
}

func (s *ChantService) GetProof(ctx context.Context, chantID string) (ProofResponse, error) {
	chant, err := s.repo.GetByID(ctx, chantID)
	if err != nil {
		return ProofResponse{}, err
	}

	block, rec, err := s.chain.FindRecord(chantID)
	if err != nil {
		return ProofResponse{}, fmt.Errorf("proof not found")
	}

	return ProofResponse{
		Chant:         chant,
		BlockIndex:    block.Index,
		BlockHash:     block.Hash,
		PreviousHash:  block.PreviousHash,
		RecordedAt:    rec.CreatedAt.Format(time.RFC3339),
		MerkleLikeRef: hashStrings(rec.ChantID, rec.PDFHash, block.Hash),
	}, nil
}

func (s *ChantService) ListBlocks() []Block {
	return s.chain.Blocks()
}

func (s *ChantService) SyncChantsFromChain(ctx context.Context) error {
	records := s.chain.Records()
	for _, rec := range records {
		chant := Chant{
			ID:          rec.ChantID,
			Title:       rec.Title,
			Description: rec.Description,
			PDFHash:     rec.PDFHash,
			CreatedAt:   rec.CreatedAt,
		}
		if err := s.repo.CreateOrIgnore(ctx, &chant); err != nil {
			return err
		}
	}
	return nil
}

func hashReader(r io.Reader) (string, error) {
	h := sha256.New()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func isPDF(filename, contentType string) bool {
	nameOk := strings.EqualFold(filepath.Ext(filename), ".pdf")
	ct := strings.ToLower(strings.TrimSpace(contentType))
	ctOk := ct == "application/pdf" || ct == "application/octet-stream" || ct == ""
	return nameOk && ctOk
}
