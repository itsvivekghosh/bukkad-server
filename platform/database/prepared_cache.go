package database

import (
	"container/list"
	"database/sql"
	"sync"
)

// StmtCache provides LRU caching of prepared statements
type StmtCache struct {
	mu      sync.RWMutex
	stmts   map[string]*StmtEntry
	order   *list.List
	maxSize int
}

type StmtEntry struct {
	query string
	stmt  *sql.Stmt
	elem  *list.Element
}

func NewStmtCache(maxSize int) *StmtCache {
	if maxSize <= 0 {
		maxSize = 1000
	}
	return &StmtCache{
		stmts:   make(map[string]*StmtEntry),
		order:   list.New(),
		maxSize: maxSize,
	}
}

func (c *StmtCache) Get(query string) (*sql.Stmt, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	if entry, ok := c.stmts[query]; ok {
		// Move to front (LRU)
		c.order.MoveToFront(entry.elem)
		return entry.stmt, true
	}
	return nil, false
}

func (c *StmtCache) Put(query string, stmt *sql.Stmt) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, ok := c.stmts[query]; ok {
		return // Already cached
	}

	// Evict if at capacity
	if len(c.stmts) >= c.maxSize {
		c.evictLRU()
	}

	elem := c.order.PushFront(query)
	c.stmts[query] = &StmtEntry{
		query: query,
		stmt:  stmt,
		elem:  elem,
	}
}

func (c *StmtCache) evictLRU() {
	if c.order.Len() == 0 {
		return
	}

	// Get oldest (back of list)
	oldest := c.order.Back()
	if oldest != nil {
		query := oldest.Value.(string)
		if entry, ok := c.stmts[query]; ok {
			entry.stmt.Close()
			delete(c.stmts, query)
		}
		c.order.Remove(oldest)
	}
}

func (c *StmtCache) Delete(query string) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if entry, ok := c.stmts[query]; ok {
		entry.stmt.Close()
		c.order.Remove(entry.elem)
		delete(c.stmts, query)
	}
}

func (c *StmtCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()

	for _, entry := range c.stmts {
		entry.stmt.Close()
	}
	c.stmts = make(map[string]*StmtEntry)
	c.order.Init()
}

func (c *StmtCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.stmts)
}