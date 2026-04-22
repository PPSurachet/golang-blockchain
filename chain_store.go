package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type ChainStore struct {
	mu       sync.RWMutex
	chain    Blockchain
	filePath string
}

func NewChainStore(path string) (*ChainStore, error) {
	store := &ChainStore{filePath: path}
	if err := store.loadOrInit(); err != nil {
		return nil, err
	}
	return store, nil
}

func (c *ChainStore) AppendRecord(rec BlockchainRecord) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	last := c.chain.Blocks[len(c.chain.Blocks)-1]
	next := Block{
		Index:        last.Index + 1,
		Timestamp:    time.Now().UTC(),
		PreviousHash: last.Hash,
		Records:      []BlockchainRecord{rec},
	}
	next.Hash = blockHash(next)

	c.chain.Blocks = append(c.chain.Blocks, next)
	return c.save()
}

func (c *ChainStore) FindRecord(chantID string) (Block, BlockchainRecord, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	for _, block := range c.chain.Blocks {
		for _, rec := range block.Records {
			if rec.ChantID == chantID {
				return block, rec, nil
			}
		}
	}
	return Block{}, BlockchainRecord{}, errors.New("record not found")
}

func (c *ChainStore) Blocks() []Block {
	c.mu.RLock()
	defer c.mu.RUnlock()

	blocks := make([]Block, len(c.chain.Blocks))
	copy(blocks, c.chain.Blocks)
	return blocks
}

func (c *ChainStore) Records() []BlockchainRecord {
	c.mu.RLock()
	defer c.mu.RUnlock()

	records := make([]BlockchainRecord, 0)
	for _, block := range c.chain.Blocks {
		records = append(records, block.Records...)
	}
	return records
}

func (c *ChainStore) loadOrInit() error {
	if err := os.MkdirAll(filepath.Dir(c.filePath), 0o755); err != nil {
		return err
	}

	_, err := os.Stat(c.filePath)
	if errors.Is(err, os.ErrNotExist) {
		c.chain = Blockchain{Blocks: []Block{createGenesisBlock()}}
		return c.save()
	}
	if err != nil {
		return err
	}

	b, err := os.ReadFile(c.filePath)
	if err != nil {
		return err
	}

	var chain Blockchain
	if err := json.Unmarshal(b, &chain); err != nil {
		return err
	}
	if len(chain.Blocks) == 0 {
		chain.Blocks = []Block{createGenesisBlock()}
	}

	if err := validateChain(chain); err != nil {
		return err
	}

	c.chain = chain
	return nil
}

func (c *ChainStore) save() error {
	b, err := json.MarshalIndent(c.chain, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(c.filePath, b, 0o644)
}

func createGenesisBlock() Block {
	b := Block{
		Index:        0,
		Timestamp:    time.Now().UTC(),
		PreviousHash: "0",
		Records:      []BlockchainRecord{},
	}
	b.Hash = blockHash(b)
	return b
}

func validateChain(chain Blockchain) error {
	if len(chain.Blocks) == 0 {
		return errors.New("empty chain")
	}

	for i := range chain.Blocks {
		curr := chain.Blocks[i]
		if curr.Hash != blockHash(curr) {
			return fmt.Errorf("invalid hash at block index %d", curr.Index)
		}
		if i == 0 {
			if curr.PreviousHash != "0" {
				return errors.New("invalid genesis previous hash")
			}
			continue
		}
		prev := chain.Blocks[i-1]
		if curr.PreviousHash != prev.Hash {
			return fmt.Errorf("broken chain at block index %d", curr.Index)
		}
	}
	return nil
}

func blockHash(b Block) string {
	recBytes, _ := json.Marshal(b.Records)
	payload := fmt.Sprintf("%d|%s|%s|%s", b.Index, b.Timestamp.UTC().Format(time.RFC3339Nano), b.PreviousHash, string(recBytes))
	s := sha256.Sum256([]byte(payload))
	return hex.EncodeToString(s[:])
}

func hashStrings(values ...string) string {
	joined := strings.Join(values, "|")
	s := sha256.Sum256([]byte(joined))
	return hex.EncodeToString(s[:])
}
